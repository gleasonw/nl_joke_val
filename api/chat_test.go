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

func TestCountChatMessage(t *testing.T) {
	emotes := map[int]Emote{}
	for id, code := range map[int]string{1: "two", 2: "LUL", 3: "KEKW"} {
		e := Emote{Code: code}
		e.ID = uint(id)
		emotes[id] = e
	}
	counter := map[int]float64{1: 0, 2: 0, 3: 0}

	for _, text := range chatMessageTexts(
		":a PRIVMSG #northernlion :LUL that was good\r\n" +
			":b PRIVMSG #northernlion :+2\r\n" +
			":c PRIVMSG #northernlion :-2\r\n" +
			":d PRIVMSG #northernlion :+2 KEKW LUL\r\n") {
		countChatMessage(text, emotes, counter, false)
	}

	if counter[2] != 2 || counter[3] != 1 || counter[1] != 2 {
		t.Fatalf("unexpected counts: %v", counter)
	}
}
