package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strings"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
	_ "github.com/lib/pq"
	"github.com/rs/cors"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
)

type RefreshTokenStore struct {
	RefreshToken string
	CreatedAt    time.Time
}

type Message struct {
	Type int
	Data []byte
}

type TwitchResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

const secondViewAggregate = "ten_second_sum"
const minuteViewAggregate = "minute_sum"
const hourlyViewAggregate = "hourly_sum"
const dailyViewAggregate = "daily_sum"
const averageDailyViewAggregate = "avg_daily_sum"
const averageHourlyViewAggregate = "avg_hourly_sum"

type LiveStatus struct {
	IsLive bool
}

type SpanQuery struct {
	Span TimeRange `query:"span" default:"9 hours" enum:"30 minutes,1 hour,9 hours,1 week,1 month,1 year,all"`
}

func (ls *LiveStatus) setLiveStatus(liveStatusUpdate bool, db *gorm.DB) {
	if !ls.IsLive && liveStatusUpdate {
		// pog!
		ls.IsLive = true
		return
	}

	if ls.IsLive && !liveStatusUpdate {
		// nl has logged off, refresh our aggregates to get the latest stream data
		tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
		yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

		aggregates := []string{secondViewAggregate, minuteViewAggregate, hourlyViewAggregate, dailyViewAggregate, averageDailyViewAggregate, averageHourlyViewAggregate}

		for _, agg := range aggregates {
			query := fmt.Sprintf("CALL refresh_continuous_aggregate('%s', '%s', '%s')", agg, yesterday, tomorrow)
			err := db.Exec(query).Error

			if err != nil {
				fmt.Println("error refreshing aggregate ", agg)
				continue
			}
		}

		ls.IsLive = false
		fmt.Println("succesfully refreshed aggregates")

		err := refreshTopClipsCache(db)

		if err != nil {
			fmt.Println("error refreshing top clips store", err)
			return
		}

	}
}

// live scroller for emotes, via websocket client-sidep
// add small peak chart to show the spike
// :)

func main() {

	// TEMPORARY (clip coverage analysis): a Railway fork of production shares
	// its Twitch credentials and a copy of its refresh tokens, so don't connect
	// to chat or refresh tokens anywhere but production.
	if name := os.Getenv("RAILWAY_ENVIRONMENT_NAME"); name != "" && name != "production" {
		fmt.Println("not the production environment (" + name + "), idling")
		for {
			time.Sleep(time.Hour)
		}
	}

	env := GetConfig()

	db, err := gorm.Open(postgres.Open(env.DatabaseUrl))

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			randomHue := rand.Float64()

			color := hsvToRGB(HSV{
				Hue:        randomHue * 360,
				Saturation: 0.6,
				Value:      0.95,
			})
			fmt.Printf("#%02x%02x%02x", color.Red, color.Green, color.Blue)

			return
		}
	}

	if err != nil {
		fmt.Println(err)
		return
	}

	// new columns must exist before chat counts are inserted
	if err := prepareScoring(db); err != nil {
		fmt.Println("error preparing clip scoring", err)
		return
	}

	liveStatus := &LiveStatus{IsLive: false}
	tokenManager := getTokenManager(db)

	go connectToTwitchChat(
		tokenManager,
		db,
		liveStatus,
	)

	router := chi.NewMux()

	router.Use(cors.Default().Handler)

	api := humachi.New(router, huma.DefaultConfig("NL chat dashboard API", "1.0.0"))

	type ThumbnailInput struct {
		ClipID string `query:"clip_id"`
	}

	huma.Get(api, "/api/thumbnail", func(ctx context.Context, input *ThumbnailInput) (*struct{ Body TwitchClip }, error) {
		var clipInDb FetchedClip
		fmt.Println("input clip id: ", input)
		err := db.Where("clip_id = ?", input.ClipID).First(&clipInDb).Error
		if err != nil {
			fmt.Println("error getting clip from db", err)
			return &struct{ Body TwitchClip }{Body: TwitchClip{}}, err
		}
		fmt.Println("clip in db: ", clipInDb)
		if clipInDb.Thumbnail != "" {
			return &struct{ Body TwitchClip }{Body: TwitchClip{ThumbnailURL: clipInDb.Thumbnail}}, nil
		}

		clip, err := fetchClipData(input.ClipID, *tokenManager)
		if err != nil {
			fmt.Println("error updating clip thumbnail", err)
			return &struct{ Body TwitchClip }{Body: TwitchClip{}}, err
		}
		db.Model(&clipInDb).Select("thumbnail").Updates(map[string]interface{}{"thumbnail": clip.ThumbnailURL})
		return &struct{ Body TwitchClip }{Body: *clip}, nil
	})

	huma.Get(api, "/api/initialize_top_clips", func(ctx context.Context, input *struct{}) (*struct{ Body bool }, error) {
		err := initializeTopClips(db)

		if err != nil {
			fmt.Println("error initializing top clips", err)
			return &struct{ Body bool }{Body: false}, err
		}
		return &struct{ Body bool }{Body: true}, nil
	})

	huma.Get(api, "/api/hero_all_time_clips", func(ctx context.Context, input *SpanQuery) (*AllTimeClipsOutput, error) {
		return heroTopClips(input, db)
	})

	huma.Put(api, "/api/refresh_top_clips_store", func(ctx context.Context, input *struct{}) (*struct{ Body bool }, error) {
		err := refreshTopClipsCache(db)
		if err != nil {
			fmt.Println("error refreshing top clips store", err)
			return &struct{ Body bool }{Body: false}, err
		}
		return &struct{ Body bool }{Body: true}, nil
	})

	huma.Get(api, "/api/clip_counts", func(ctx context.Context, input *ClipCountsInput) (*ClipCountsOutput, error) {
		return selectClipsFromEmotePeaks(*input, db)
	})

	huma.Get(api, "/api/series", func(ctx context.Context, input *SeriesInputForEmotes) (*TimeSeriesOutput, error) {
		fmt.Println(input.EmoteIDs)
		return selectSeries(*input, db)
	})

	huma.Get(api, "/api/series_greatest", func(ctx context.Context, input *SeriesInput) (*TimeSeriesOutput, error) {
		return selectSeriesForGreatest(*input, db)
	})

	huma.Get(api, "/api/latest_series", func(ctx context.Context, input *SeriesInputForEmotes) (*TimeSeriesOutput, error) {
		return selectLatestSeries(*input, db)
	})

	huma.Get(api, "/api/latest_greatest_series", func(ctx context.Context, input *SeriesInputForEmotes) (*TimeSeriesOutput, error) {
		return selectLatestGreatestTimeSeries(*input, db)
	})

	huma.Get(api, "/api/latest_trendiest_series", func(ctx context.Context, input *SeriesInputForEmotes) (*TimeSeriesOutput, error) {
		return selectLatestTrendiestTimeSeries(*input, db)
	})

	huma.Get(api, "/api/clip", func(ctx context.Context, input *NearestClipInput) (*NearestClipOutput, error) {
		return selectNearestClip(*input, db)
	})

	huma.Get(api, "/api/is_live", func(ctx context.Context, input *struct{}) (*struct{ Body bool }, error) {
		return &struct{ Body bool }{liveStatus.IsLive}, nil
	})

	huma.Get(api, "/api/emote_growth", func(ctx context.Context, input *EmotePerformanceInput) (*TopPerformingEmotesOutput, error) {
		return selectPercentGrowthDay(*input, db)
	})

	huma.Get(api, "/api/latest_emote_growth", func(ctx context.Context, input *LatestEmotePerformanceInput) (*LatestEmotePerformanceOutput, error) {
		return selectLatestPercentGrowth(*input, db)
	})

	huma.Get(api, "/api/stream_winners", func(ctx context.Context, input *StreamWinnersInput) (*StreamWinnersOutput, error) {
		return selectStreamWinners(*input, db)
	})

	huma.Get(api, "/api/emote_sums", func(ctx context.Context, input *EmoteSumInput) (*EmoteSumOutput, error) {
		return selectSums(db, *input)
	})

	huma.Get(api, "/api/latest_emote_sums", func(ctx context.Context, input *LatestEmoteSumInput) (*EmoteSumOutput, error) {
		return selectLatestSums(*input, db)
	})

	type PreviousStreamDateInput struct {
		From time.Time `query:"from"`
	}

	// todo: eventually we should just include all data for a date in a single query
	// reduce some round trips
	huma.Get(api, "/api/previous_stream_date", func(ctx context.Context, input *PreviousStreamDateInput) (*struct{ Body time.Time }, error) {
		psql := statementBuilder()
		var query squirrel.SelectBuilder
		if input.From.IsZero() {
			query = psql.
				Select("DATE(MAX(created_at))").
				From("emote_counts").
				Where(psql.
					Select("DATE(max(created_at))").
					From("emote_counts").
					Prefix("created_at < (").
					Suffix(")"))

		} else {
			query = psql.
				Select("DATE(max(created_at))").
				From("emote_counts").
				Where(squirrel.Lt{"created_at": input.From})
		}

		queryString, args, _ := query.ToSql()

		return scanStreamDate(db, queryString, args)

	})

	huma.Get(api, "/api/next_stream_date", func(ctx context.Context, input *PreviousStreamDateInput) (*struct{ Body time.Time }, error) {

		if input.From.IsZero() {
			return nil, fmt.Errorf("from date is required")
		}

		query := statementBuilder().
			Select("DATE(min(created_at))").
			From("emote_counts").
			Where(squirrel.Gt{"created_at": input.From.Add(time.Hour * 24)})

		queryString, args, _ := query.ToSql()

		return scanStreamDate(db, queryString, args)
	})

	type EmoteOutput struct {
		Body []Emote
	}

	huma.Get(api, "/api/emotes", func(ctx context.Context, input *struct{}) (*EmoteOutput, error) {
		trackedEmotes, err := getEmotesInDB(db)

		emotes := make([]Emote, 0, len(trackedEmotes))

		for _, emote := range trackedEmotes {
			emotes = append(emotes, emote)
		}

		if err != nil {
			fmt.Println("Error getting emotes:", err)
			return nil, err
		}

		return &EmoteOutput{Body: emotes}, nil

	})

	port := fmt.Sprintf(":%s", os.Getenv("PORT"))
	fmt.Println("Listening on port", port)

	listenError := http.ListenAndServe(port, router)

	if listenError != nil {
		fmt.Println(listenError)
	}
}

func scanStreamDate(db *gorm.DB, queryString string, args []interface{}) (*struct{ Body time.Time }, error) {
	var date sql.NullTime

	if err := db.Raw(queryString, args...).Row().Scan(&date); err != nil {
		return nil, err
	}

	if !date.Valid {
		return nil, huma.Error404NotFound("no stream found")
	}

	return &struct{ Body time.Time }{Body: date.Time}, nil
}

func getChatCountEmotes() (map[string]bool, []string) {
	val := reflect.ValueOf(ChatCounts{})
	validColumnSet := make(map[string]bool, val.NumField())
	emotes := make([]string, 0, val.NumField())

	for i := 0; i < val.NumField(); i++ {
		jsonTag := val.Type().Field(i).Tag.Get("json")
		if jsonTag != "-" && jsonTag != "time" {
			validColumnSet[jsonTag] = true
			emotes = append(emotes, jsonTag)
		}
	}

	return validColumnSet, emotes

}

func getTokenManager(db *gorm.DB) *TokenManager {
	tokens, err := tryUseLatestRefreshToken(db)

	if err != nil {
		tokens, err = getTwitchWithAuthCode(db)
		if err != nil {
			panic("Error getting Twitch token!")
		}
	}
	return &TokenManager{AccessToken: tokens.AccessToken, _refreshToken: tokens.RefreshToken}
}

type TokenManager struct {
	AccessToken   string
	_refreshToken string
}

func (t *TokenManager) RefreshToken(db *gorm.DB) error {
	response, err := refreshTwitchToken(db, t._refreshToken)

	if err != nil {
		fmt.Println("Error refreshing Twitch token:", err)
		return err
	}

	t._refreshToken = response.RefreshToken
	t.AccessToken = response.AccessToken

	return nil
}

const nlBroadcasterID = "14371185"

// connectToTwitchChat keeps a read-only chat connection alive forever,
// reconnecting with backoff. Counted batches are handed to a single persister
// goroutine so token refreshes and live-status changes never race.
func connectToTwitchChat(tokenManager *TokenManager, db *gorm.DB, liveStatus *LiveStatus) {
	batches := make(chan []EmoteCount, 32)
	go persistBatches(db, batches, tokenManager, liveStatus)

	const minBackoff = 5 * time.Second
	const maxBackoff = 5 * time.Minute
	backoff := minBackoff

	for {
		started := time.Now()
		err := runChatSession(db, batches)
		fmt.Println("Twitch chat session ended:", err)

		if time.Since(started) > 2*time.Minute {
			backoff = minBackoff
		}

		fmt.Println("Reconnecting to Twitch chat in", backoff)
		time.Sleep(backoff)

		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}

func runChatSession(db *gorm.DB, batches chan<- []EmoteCount) error {
	initEmotesToTrack, err := getTrackingEmotes(db)
	if err != nil {
		return fmt.Errorf("getting initial emotes: %w", err)
	}

	conn, _, err := websocket.DefaultDialer.Dial("wss://irc-ws.chat.twitch.tv:443", nil)
	if err != nil {
		return fmt.Errorf("connecting to Twitch IRC: %w", err)
	}
	defer conn.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// we only read chat, so an anonymous login is enough and never expires
	conn.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("NICK justinfan%d", 10000+rand.Intn(80000))))
	conn.WriteMessage(websocket.TextMessage, []byte("JOIN #northernlion"))

	incomingMessages := make(chan Message)
	go readChatMessages(ctx, conn, incomingMessages, cancel)

	latestEmotes := make(chan map[int]Emote)
	go syncTrackingEmotes(db, latestEmotes, ctx)

	countEmotes(ctx, incomingMessages, initEmotesToTrack, latestEmotes, batches)

	return ctx.Err()
}

func getTrackingEmotes(db *gorm.DB) (map[int]Emote, error) {
	emotes, err := getEmotesInDB(db)

	if err != nil {
		return nil, err
	}

	// delete the combined columns
	for id, emote := range emotes {
		if emote.Code == lul_kekw_icant || emote.Code == pog_pogcrazy_letsgo {
			delete(emotes, id)
		}
	}

	return emotes, nil
}

func getEmotesInDB(db *gorm.DB) (map[int]Emote, error) {
	var emotes []Emote
	err := db.Find(&emotes).Error

	idToEmote := make(map[int]Emote)
	for _, emote := range emotes {
		idToEmote[int(emote.ID)] = emote
	}

	return idToEmote, err
}

func syncTrackingEmotes(db *gorm.DB, trackingEmotesOut chan<- map[int]Emote, ctx context.Context) {
	refreshTimer := time.NewTicker(20 * time.Second)
	defer refreshTimer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-refreshTimer.C:
			bttvEmotes, err := fetchNlEmotesFromBTTV()

			if err != nil {
				fmt.Println("Error getting latest BTTV emotes:", err)
				continue
			}

			emotes, err := getTrackingEmotes(db)

			if err != nil {
				fmt.Println("Error getting current emotes in db:", err)
				continue
			}

			currentTrackedCodes := make(map[string]bool)

			for _, emote := range emotes {
				currentTrackedCodes[emote.Code] = true
			}

			for _, bttvEmote := range bttvEmotes.Emotes {
				if _, ok := currentTrackedCodes[bttvEmote.Code]; !ok {
					fmt.Println("inserting new emote", bttvEmote.Code)

					randomHue := rand.Float64()

					color := hsvToRGB(HSV{
						Hue:        randomHue * 360,
						Saturation: 0.6,
						Value:      0.95,
					})

					newEmote := Emote{
						Code:     bttvEmote.Code,
						Url:      fmt.Sprintf("https://cdn.betterttv.net/emote/%s/2x.webp", bttvEmote.ID),
						HexColor: fmt.Sprintf("#%02x%02x%02x", color.Red, color.Green, color.Blue),
					}

					err := db.Create(&newEmote).Error

					if err != nil {
						fmt.Println("Error creating new emote:", err)
						continue
					}

				}
			}

			updatedEmotes, err := getTrackingEmotes(db)

			if err != nil {
				fmt.Println("Error getting updated db emotes:", err)
				continue
			}

			select {
			case trackingEmotesOut <- updatedEmotes:
			case <-ctx.Done():
				return
			}
		}
	}

}

// Twitch sends a PING roughly every 5 minutes; if we hear nothing for longer
// than this the connection is dead and we should reconnect instead of hanging.
const chatReadTimeout = 7 * time.Minute

func readChatMessages(ctx context.Context, conn *websocket.Conn, incomingMessages chan<- Message, cancel context.CancelFunc) {
	defer cancel()

	for {
		conn.SetReadDeadline(time.Now().Add(chatReadTimeout))
		messageType, messageData, err := conn.ReadMessage()

		if err != nil {
			fmt.Println("Error reading message:", err)
			return
		}

		text := string(messageData)

		if strings.HasPrefix(text, "PING") {
			conn.WriteMessage(websocket.TextMessage, []byte("PONG :tmi.twitch.tv"))
			continue
		}

		if strings.HasPrefix(text, ":tmi.twitch.tv RECONNECT") {
			fmt.Println("Twitch asked us to reconnect")
			return
		}

		select {
		case incomingMessages <- Message{Type: messageType, Data: messageData}:
		case <-ctx.Done():
			return
		}
	}
}

func countEmotes(
	ctx context.Context,
	message <-chan Message,
	trackingEmotes map[int]Emote,
	emoteUpdates <-chan map[int]Emote,
	batches chan<- []EmoteCount,
) {
	env := GetConfig()
	postInterval := time.NewTicker(10 * time.Second)
	defer postInterval.Stop()

	var counter *tickCounter

	resetCounter := func() {
		counter = newTickCounter(trackingEmotes)
	}

	resetCounter()

	for {
		select {
		case msg := <-message:
			for _, chat := range chatMessages(string(msg.Data)) {
				countChatMessage(chat, trackingEmotes, counter, env.Debug)
			}

		case <-postInterval.C:
			counts := make([]EmoteCount, 0, len(counter.counts))

			for emoteId, count := range counter.counts {
				emote, ok := trackingEmotes[emoteId]
				if !ok {
					continue
				}
				chatters := int(counter.chatters[emoteId])
				counts = append(counts, EmoteCount{
					Count:    int(count),
					Chatters: &chatters,
					EmoteID:  int(emote.ID),
				})
			}

			resetCounter()

			select {
			case batches <- counts:
			default:
				fmt.Println("persister is backed up, dropping a batch of counts")
			}

		case refreshedEmotes := <-emoteUpdates:
			for _, emote := range refreshedEmotes {
				if _, ok := trackingEmotes[int(emote.ID)]; !ok {
					fmt.Println("new emote", emote.Code)
				}
				counter.track(int(emote.ID))
			}
			trackingEmotes = refreshedEmotes

		case <-ctx.Done():
			return
		}
	}
}

func persistBatches(db *gorm.DB, batches <-chan []EmoteCount, tokenManager *TokenManager, liveStatus *LiveStatus) {
	for counts := range batches {
		persistCountsIfLive(db, counts, tokenManager, liveStatus)
	}
}

// lastClipError avoids logging the same clip failure every 10 seconds.
var lastClipError string

func persistCountsIfLive(
	db *gorm.DB,
	counts []EmoteCount,
	tokenManager *TokenManager,
	liveStatus *LiveStatus,
) {
	env := GetConfig()

	live, err := withTokenRefresh(db, tokenManager, func() (bool, error) {
		return isStreamLive(tokenManager.AccessToken)
	})

	if err != nil {
		// can't tell, so trust whatever we knew last
		fmt.Println("Error checking if stream is live:", err)
		live = liveStatus.IsLive
	}

	liveStatus.setLiveStatus(live, db)

	if !live {
		return
	}

	clipID := noClipSentinel

	clipResult := makeClip(tokenManager.AccessToken)
	if clipResult.error == "unauthorized" {
		if err := tokenManager.RefreshToken(db); err == nil {
			clipResult = makeClip(tokenManager.AccessToken)
		}
	}

	if clipResult.clipID != "" {
		if err := db.Create(&FetchedClip{ClipID: clipResult.clipID}).Error; err != nil {
			fmt.Println("Error saving clip:", err)
		} else {
			clipID = clipResult.clipID
		}
		lastClipError = ""
	} else if clipResult.error != lastClipError {
		// counts are still saved; the clip is a nice-to-have
		fmt.Println("Error creating clip (saving counts without one):", clipResult.error)
		lastClipError = clipResult.error
	}

	now := time.Now()
	for i := range counts {
		counts[i].ClipID = clipID
		counts[i].CreatedAt = now
	}

	if err := db.Create(&counts).Error; err != nil {
		fmt.Println("Error inserting into db:", err)
		return
	}

	if env.Debug {
		fmt.Println("successfully inserted counts with clip", clipID)
	}
}

// withTokenRefresh runs a Twitch call, refreshing the access token and retrying
// once if Twitch says we're unauthorized.
func withTokenRefresh[T any](db *gorm.DB, tokenManager *TokenManager, call func() (T, error)) (T, error) {
	result, err := call()
	if err != errUnauthorized {
		return result, err
	}

	fmt.Println("Unauthorized, refreshing token")
	if refreshErr := tokenManager.RefreshToken(db); refreshErr != nil {
		return result, refreshErr
	}

	return call()
}

var errUnauthorized = fmt.Errorf("unauthorized")

func isStreamLive(authToken string) (bool, error) {
	env := GetConfig()

	req, err := http.NewRequest("GET", "https://api.twitch.tv/helix/streams?user_id="+nlBroadcasterID, nil)
	if err != nil {
		return false, err
	}

	req.Header.Set("Client-Id", env.ClientId)
	req.Header.Set("Authorization", "Bearer "+splitAndGetLast(authToken, ":"))

	resp, err := twitchHTTPClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return false, errUnauthorized
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, err
	}

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("get streams returned %d: %s", resp.StatusCode, truncate(string(body), 300))
	}

	var streams struct {
		Data []struct {
			Type string `json:"type"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &streams); err != nil {
		return false, err
	}

	for _, stream := range streams.Data {
		if stream.Type == "live" {
			return true, nil
		}
	}

	return false, nil
}

var twitchHTTPClient = &http.Client{Timeout: 15 * time.Second}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func splitAndGetLast(text string, splitter string) string {
	split_text := strings.Split(text, splitter)
	last := len(split_text) - 1
	return split_text[last]
}

type chatMessage struct {
	User string
	Text string
}

// Twitch often packs several IRC lines into one websocket frame, so pull out
// every chat message rather than just the last one.
func chatMessages(frame string) []chatMessage {
	const marker = " PRIVMSG #northernlion :"
	messages := []chatMessage{}

	for _, line := range strings.Split(frame, "\r\n") {
		idx := strings.Index(line, marker)
		if idx == -1 {
			continue
		}
		// prefix looks like ":nick!nick@nick.tmi.twitch.tv"
		user := strings.TrimPrefix(line[:idx], ":")
		if bang := strings.Index(user, "!"); bang != -1 {
			user = user[:bang]
		}
		messages = append(messages, chatMessage{User: user, Text: line[idx+len(marker):]})
	}

	return messages
}

func chatMessageTexts(frame string) []string {
	texts := []string{}
	for _, message := range chatMessages(frame) {
		texts = append(texts, message.Text)
	}
	return texts
}

// tickCounter accumulates one 10 second tick of chat. counts is every
// matching message; chatters lets each user contribute at most once per emote
// per tick, so a few people spamming can't inflate a moment.
type tickCounter struct {
	counts   map[int]float64
	chatters map[int]float64
	seen     map[int]map[string]struct{}
}

func newTickCounter(trackingEmotes map[int]Emote) *tickCounter {
	tc := &tickCounter{
		counts:   make(map[int]float64),
		chatters: make(map[int]float64),
		seen:     make(map[int]map[string]struct{}),
	}
	for _, emote := range trackingEmotes {
		tc.track(int(emote.ID))
	}
	return tc
}

func (tc *tickCounter) track(emoteID int) {
	if _, ok := tc.counts[emoteID]; !ok {
		tc.counts[emoteID] = 0
		tc.chatters[emoteID] = 0
	}
}

func (tc *tickCounter) add(emoteID int, user string, value float64) {
	tc.counts[emoteID] += value

	if user == "" {
		tc.chatters[emoteID] += value
		return
	}
	if tc.seen[emoteID] == nil {
		tc.seen[emoteID] = make(map[string]struct{})
	}
	if _, ok := tc.seen[emoteID][user]; ok {
		return
	}
	tc.seen[emoteID][user] = struct{}{}
	tc.chatters[emoteID] += value
}

func countChatMessage(chat chatMessage, trackingEmotes map[int]Emote, counter *tickCounter, debug bool) {
	twoEmoteId := -1

	for _, emote := range trackingEmotes {
		if emote.Code == "two" {
			twoEmoteId = int(emote.ID)
			continue
		}
		if strings.Contains(chat.Text, emote.Code) {
			if debug {
				fmt.Println("found emote", emote.Code)
			}
			counter.add(int(emote.ID), chat.User, 1)
		}
	}

	if twoEmoteId == -1 {
		return
	}

	var vote float64
	if strings.Contains(chat.Text, "+") {
		vote = parseVal(splitAndGetLast(chat.Text, "+"))
	} else if strings.Contains(chat.Text, "-") {
		vote = -parseVal(splitAndGetLast(chat.Text, "-"))
	}
	// only real votes mark the user as seen, so "+1" doesn't swallow a later "+2"
	if vote != 0 {
		counter.add(twoEmoteId, chat.User, vote)
	}
}

func parseVal(text string) float64 {
	if strings.Contains(text, "2") {
		return 2
	}
	return 0
}

type ClipResponse struct {
	Data []struct {
		Id string `json:"id"`
	} `json:"data"`
}

type CreateClipResponse struct {
	error  string
	clipID string
}

type TwitchCipResponse struct {
	Data []TwitchClip `json:"data"`
}

type TwitchClip struct {
	ID            string  `json:"id"`
	BroadcasterID string  `json:"broadcaster_id"`
	CreatedAt     string  `json:"created_at"`
	Duration      float64 `json:"duration"`
	ThumbnailURL  string  `json:"thumbnail_url"`
	VideoID       string  `json:"video_id"`
}

func makeClip(authToken string) CreateClipResponse {
	env := GetConfig()

	// Twitch documents these as query params. Don't send a duration: Twitch
	// rejects anything over 60s, and our old "90" broke clipping in Dec 2025.
	params := url.Values{}
	params.Set("broadcaster_id", nlBroadcasterID)
	params.Set("has_delay", "false")

	req, err := http.NewRequest("POST", "https://api.twitch.tv/helix/clips?"+params.Encode(), nil)
	if err != nil {
		return CreateClipResponse{error: "error creating request"}
	}

	req.Header.Set("Client-Id", env.ClientId)
	req.Header.Set("Authorization", "Bearer "+splitAndGetLast(authToken, ":"))

	resp, err := twitchHTTPClient.Do(req)
	if err != nil {
		return CreateClipResponse{error: fmt.Sprintf("error making request: %v", err)}
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return CreateClipResponse{error: "unauthorized"}
	}

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return CreateClipResponse{error: "error reading response body"}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return CreateClipResponse{error: fmt.Sprintf("create clip returned %d: %s", resp.StatusCode, truncate(string(responseBody), 300))}
	}

	var responseObject ClipResponse
	err = json.Unmarshal(responseBody, &responseObject)
	if err != nil {
		return CreateClipResponse{error: "error unmarshaling response body"}
	}

	if len(responseObject.Data) > 0 {
		return CreateClipResponse{clipID: responseObject.Data[0].Id}
	}

	return CreateClipResponse{error: fmt.Sprintf("no clip in response: %s", truncate(string(responseBody), 300))}
}

func getTwitchWithAuthCode(db *gorm.DB) (TwitchResponse, error) {
	env := GetConfig()

	fmt.Println("Authorizing Twitch with client code")

	data := url.Values{}
	data.Set("client_id", env.ClientId)
	data.Set("client_secret", env.ClientSecret)
	data.Set("code", os.Getenv("CLIENT_CODE"))
	data.Set("redirect_uri", "http://localhost:3000")
	data.Set("grant_type", "authorization_code")

	return getTwitchAuthResponse(data, db)
}

func refreshTwitchToken(db *gorm.DB, refreshToken string) (TwitchResponse, error) {
	env := GetConfig()
	fmt.Println("Refreshing Twitch auth with refresh token")

	data := url.Values{}
	data.Set("client_id", env.ClientId)
	data.Set("client_secret", env.ClientSecret)
	data.Set("grant_type", "refresh_token")
	data.Set("refresh_token", refreshToken)

	return getTwitchAuthResponse(data, db)

}

func getTwitchAuthResponse(data url.Values, db *gorm.DB) (TwitchResponse, error) {
	req, err := http.NewRequest("POST", "https://id.twitch.tv/oauth2/token", strings.NewReader(data.Encode()))
	if err != nil {
		return TwitchResponse{}, err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return TwitchResponse{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return TwitchResponse{}, err
	}

	var twitchResponse TwitchResponse
	err = json.Unmarshal(body, &twitchResponse)
	if err != nil {
		fmt.Println(err)
		return TwitchResponse{}, err
	}
	if twitchResponse.AccessToken == "" || twitchResponse.RefreshToken == "" {
		fmt.Println("Tokens are empty. Body was:", string(body))
		return TwitchResponse{}, fmt.Errorf("tokens are empty")
	}

	db.Create(&RefreshTokenStore{RefreshToken: twitchResponse.RefreshToken, CreatedAt: time.Now()})

	return twitchResponse, nil
}

func tryUseLatestRefreshToken(db *gorm.DB) (TwitchResponse, error) {
	var refreshTokenStore RefreshTokenStore
	db.Order("created_at desc").First(&refreshTokenStore)

	if refreshTokenStore.RefreshToken != "" {
		return refreshTwitchToken(db, refreshTokenStore.RefreshToken)
	}

	return TwitchResponse{}, fmt.Errorf("no refresh token found")
}
