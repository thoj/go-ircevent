package irc

import (
	"io/ioutil"
	"net"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding"
)

func TestDisconnectDrainsBufferedMessages(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()
	irc := IRC("nick", "user")
	irc.socket = client
	irc.Encoding = encoding.Nop
	irc.Timeout = time.Second
	irc.Error = make(chan error, 2)
	irc.pwrite = make(chan string, 10)

	const message = "PRIVMSG #test :hello"
	for i := 0; i < cap(irc.pwrite); i++ {
		irc.SendRaw(message)
	}

	irc.Add(1)
	go irc.writeLoop()
	go irc.Disconnect()

	if err := server.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	got, err := ioutil.ReadAll(server)
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Repeat(message+"\r\n", cap(irc.pwrite)); string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
