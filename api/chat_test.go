package main

import "testing"

func TestChatMessageTextsSplitsBundledFrames(t *testing.T) {
	frame := ":a!a@a.tmi.twitch.tv PRIVMSG #northernlion :LUL that was good\r\n" +
		":b!b@b.tmi.twitch.tv PRIVMSG #northernlion :+2\r\n" +
		":c!c@c.tmi.twitch.tv JOIN #northernlion\r\n" +
		":d!d@d.tmi.twitch.tv PRIVMSG #northernlion :KEKW LUL\r\n"

	texts := chatMessageTexts(frame)
	want := []string{"LUL that was good", "+2", "KEKW LUL"}

	if len(texts) != len(want) {
		t.Fatalf("got %d messages %q, want %d", len(texts), texts, len(want))
	}
	for i := range want {
		if texts[i] != want[i] {
			t.Errorf("message %d = %q, want %q", i, texts[i], want[i])
		}
	}
}

func testEmotes() map[int]Emote {
	emotes := map[int]Emote{}
	for id, code := range map[int]string{1: "two", 2: "LUL", 3: "KEKW"} {
		e := Emote{Code: code}
		e.ID = uint(id)
		emotes[id] = e
	}
	return emotes
}

func TestCountChatMessage(t *testing.T) {
	emotes := testEmotes()
	counter := newTickCounter(emotes)

	for _, chat := range chatMessages(
		":a PRIVMSG #northernlion :LUL that was good\r\n" +
			":b PRIVMSG #northernlion :+2\r\n" +
			":c PRIVMSG #northernlion :-2\r\n" +
			":d PRIVMSG #northernlion :+2 KEKW LUL\r\n") {
		countChatMessage(chat, emotes, counter, false)
	}

	if counter.counts[2] != 2 || counter.counts[3] != 1 || counter.counts[1] != 2 {
		t.Fatalf("unexpected counts: %v", counter.counts)
	}
	if counter.chatters[2] != 2 || counter.chatters[3] != 1 || counter.chatters[1] != 2 {
		t.Fatalf("unexpected chatters: %v", counter.chatters)
	}
}

func TestChatMessagesParsesUser(t *testing.T) {
	got := chatMessages(":some_user!some_user@some_user.tmi.twitch.tv PRIVMSG #northernlion :LUL\r\n")
	if len(got) != 1 || got[0].User != "some_user" || got[0].Text != "LUL" {
		t.Fatalf("got %+v", got)
	}
}

func TestChattersCountEachUserOncePerTick(t *testing.T) {
	emotes := testEmotes()
	counter := newTickCounter(emotes)

	frame := ""
	for i := 0; i < 5; i++ {
		frame += ":spammer!spammer@spammer.tmi.twitch.tv PRIVMSG #northernlion :LUL LUL\r\n"
		frame += ":spammer!spammer@spammer.tmi.twitch.tv PRIVMSG #northernlion :+2\r\n"
	}
	frame += ":viewer!viewer@viewer.tmi.twitch.tv PRIVMSG #northernlion :+1\r\n"
	frame += ":viewer!viewer@viewer.tmi.twitch.tv PRIVMSG #northernlion :LUL\r\n"
	frame += ":viewer!viewer@viewer.tmi.twitch.tv PRIVMSG #northernlion :-2\r\n"

	for _, chat := range chatMessages(frame) {
		countChatMessage(chat, emotes, counter, false)
	}

	if counter.counts[2] != 6 || counter.chatters[2] != 2 {
		t.Errorf("LUL counts=%v chatters=%v, want 6 and 2", counter.counts[2], counter.chatters[2])
	}
	// "+1" isn't a vote, so viewer's later -2 still counts
	if counter.counts[1] != 8 || counter.chatters[1] != 0 {
		t.Errorf("two counts=%v chatters=%v, want 8 and 0", counter.counts[1], counter.chatters[1])
	}

	fresh := newTickCounter(emotes)
	if fresh.chatters[2] != 0 || len(fresh.seen) != 0 {
		t.Errorf("new tick should start empty")
	}
}
