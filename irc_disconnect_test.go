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

func TestWriteLoopErrorDoesNotDeadlockCallbackSend(t *testing.T) {
	client, server := net.Pipe()
	irc := IRC("nick", "user")
	irc.socket = client
	irc.Encoding = encoding.Nop
	irc.Timeout = 200 * time.Millisecond
	irc.Error = make(chan error, 10)
	irc.pwrite = make(chan string, 2)

	// Close server side so writeLoop hits a write error immediately while
	// a simulated callback still sends more messages than pwrite's buffer.
	_ = server.Close()

	irc.Add(1)
	go irc.writeLoop()

	// Trigger writeLoop error.
	irc.SendRaw("PING 1")

	select {
	case err := <-irc.Error:
		if err == nil {
			t.Fatal("expected non-nil write error")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for writeLoop error")
	}

	// Simulate callbacks continuing to call SendRaw after writeLoop hit a write error,
	// both before and after Loop/Disconnect closes irc.end.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < cap(irc.pwrite)+5; i++ {
			irc.SendRaw("PRIVMSG #test :after write error")
		}
		close(irc.end)
		for i := 0; i < cap(irc.pwrite)+5; i++ {
			irc.SendRaw("PRIVMSG #test :after end closed")
		}
		irc.Wait()
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("deadlock: SendRaw / Wait blocked after writeLoop exited with error")
	}
}
