package irc

import (
	"io"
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

func TestReconnectClosesPreviousConnection(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	oldSocket, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer oldSocket.Close()
	oldServerSocket, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer oldServerSocket.Close()

	client := IRC("nick", "user")
	client.Timeout = time.Second
	client.PingFreq = time.Second
	client.Server = listener.Addr().String()
	client.socket = oldSocket

	serverResult := make(chan error, 1)
	go func() {
		if _, err := io.Copy(io.Discard, oldServerSocket); err != nil {
			serverResult <- err
			return
		}
		conn, err := listener.Accept()
		if err != nil {
			serverResult <- err
			return
		}
		conn.Close()
		serverResult <- nil
	}()

	if err := client.Reconnect(); err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect()

	select {
	case err := <-serverResult:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("previous connection remained open after reconnect")
	}
}
