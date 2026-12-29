package irc

import (
	"testing"
)

func checkResult(t *testing.T, event *Event) {
	if event.Nick != "nick" {
		t.Fatal("Parse failed: nick")
	}
	if event.User != "~user" {
		t.Fatal("Parse failed: user")
	}
	if event.Code != "PRIVMSG" {
		t.Fatal("Parse failed: code")
	}
	if event.Arguments[0] != "#channel" {
		t.Fatal("Parse failed: channel")
	}
	if event.Arguments[1] != "message text" {
		t.Fatal("Parse failed: message")
	}
}

func TestParse(t *testing.T) {
	event, err := parseToEvent(":nick!~user@host PRIVMSG #channel :message text")
	if err != nil {
		t.Fatal("Parse PRIVMSG failed")
	}
	checkResult(t, event)
}

func TestParseTags(t *testing.T) {
	event, err := parseToEvent("@tag;+tag2=raw+:=,escaped\\:\\s\\\\ :nick!~user@host PRIVMSG #channel :message text")
	if err != nil {
		t.Fatal("Parse PRIVMSG with tags failed")
	}
	checkResult(t, event)
	t.Logf("%s", event.Tags)
	if _, ok := event.Tags["tag"]; !ok {
		t.Fatal("Parsing value-less tag failed")
	}
	if event.Tags["+tag2"] != "raw+:=,escaped; \\" {
		t.Fatal("Parsing tag failed")
	}
}

func TestParseTagEscapesOnce(t *testing.T) {
	for _, tc := range []struct{ encoded, want string }{
		{`C:\\src\\new`, `C:\src\new`},
		{`\\:\\s\\r\\n`, `\:\s\r\n`},
		{`\\\s\:\r\n`, "\\ ;\r\n"},
	} {
		event, err := parseToEvent("@path=" + tc.encoded + " :nick!~user@host PRIVMSG #channel :message text")
		if err != nil {
			t.Fatal(err)
		}
		if got := event.Tags["path"]; got != tc.want {
			t.Errorf("tag %q decoded to %q, want %q", tc.encoded, got, tc.want)
		}
	}
}

func TestParseRepeatedSpaces(t *testing.T) {
	event, err := parseToEvent("@id=1  :nick!~user@host  PRIVMSG  #channel  :message  text")
	if err != nil {
		t.Fatal(err)
	}
	if event.Nick != "nick" || event.Code != "PRIVMSG" {
		t.Fatalf("got nick %q and code %q", event.Nick, event.Code)
	}
	if len(event.Arguments) != 2 || event.Arguments[0] != "#channel" || event.Arguments[1] != "message  text" {
		t.Fatalf("got arguments %q", event.Arguments)
	}
}

func TestParseMissingCommand(t *testing.T) {
	for _, msg := range []string{"@id=1   ", ":server  "} {
		if _, err := parseToEvent(msg); err == nil {
			t.Errorf("expected an error for %q", msg)
		}
	}
}
