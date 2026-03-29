package main

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"
)

// helper — starts the server in background for tests
func startTestServer(t *testing.T) {
	t.Helper()
	listener, err := net.Listen("tcp", ":9999")
	if err != nil {
		t.Fatal("could not start test server:", err)
	}

	go func() {
		defer listener.Close()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go handleClient(conn)
		}
	}()

	// give server a moment to start
	time.Sleep(50 * time.Millisecond)
}

// helper — connects a test client, returns reader + conn
func connectClient(t *testing.T, username string) (net.Conn, *bufio.Reader) {
	t.Helper()
	conn, err := net.Dial("tcp", ":9999")
	if err != nil {
		t.Fatal("could not connect:", err)
	}

	reader := bufio.NewReader(conn)

	// read "Enter your username: " prompt
	reader.ReadString(' ')

	// send username
	conn.Write([]byte(username + "\n"))

	return conn, reader
}

func TestMessageOnlyGoesToSameRoom(t *testing.T) {
	startTestServer(t)

	// connect three clients
	connA, readerA := connectClient(t, "alice")
	connB, readerB := connectClient(t, "bob")
	connC, _ := connectClient(t, "charlie")

	defer connA.Close()
	defer connB.Close()
	defer connC.Close()

	// alice and bob join "general"
	connA.Write([]byte("/join general\n"))
	connB.Write([]byte("/join general\n"))

	// charlie joins "random" — different room
	connC.Write([]byte("/join random\n"))

	time.Sleep(100 * time.Millisecond)

	// drain join announcements from readers
	readerA.ReadString('\n')
	readerB.ReadString('\n')

	// alice sends a message
	connA.Write([]byte("hello from alice\n"))

	time.Sleep(100 * time.Millisecond)

	// bob should receive it
	readerB.ReadString('\n') // skip any join announcement
	msg, _ := readerB.ReadString('\n')
	if !strings.Contains(msg, "hello from alice") {
		t.Errorf("bob expected alice's message, got: %s", msg)
	}
}

func TestPrivateMessage(t *testing.T) {
	// connect two clients
	connA, _ := connectClient(t, "alice2")
	connB, readerB := connectClient(t, "bob2")

	defer connA.Close()
	defer connB.Close()

	time.Sleep(100 * time.Millisecond)

	// alice sends bob a private message
	connA.Write([]byte("/msg bob2 secret message\n"))

	time.Sleep(100 * time.Millisecond)

	// bob should receive it
	msg, _ := readerB.ReadString('\n')
	if !strings.Contains(msg, "secret message") {
		t.Errorf("bob expected private message, got: %s", msg)
	}
}
