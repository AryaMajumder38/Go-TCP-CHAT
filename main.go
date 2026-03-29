package main

import (
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
)

type message struct {
	sender     net.Conn
	text       string
	senderRoom string
}

type Client struct {
	conn     net.Conn
	username string
	room     string
}

var broadcast = make(chan message)
var clients = make(map[net.Conn]*Client)
var mu = &sync.Mutex{}

//var rooms = make(map[string]*Queue[string])

func main() {

	initRedis()
	// Listen on TCP port 8080 on all interfaces.

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Print("Listerning on port 8080")

	go broadcaster()

	for {
		conn, err := listener.Accept()

		if err != nil {
			log.Println("Error accepting connection: ", err)
			continue
		}
		fmt.Println("new client connected")
		go handleClient(conn)
		// conn.Close()
	}

	//defer listener.Close()
}

func handleClient(conn net.Conn) {
	defer func() {
		mu.Lock()
		delete(clients, conn)
		mu.Unlock()
		conn.Close()
		fmt.Println("client disconnected")
	}()

	// Step 1 — ask for username
	conn.Write([]byte("Enter your username: "))
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		return
	}
	username := strings.TrimSpace(string(buf[:n]))

	// Step 2 — handle blank username
	if username == "" {
		username = "anonymous"
	}

	// Step 3 — add client to map with default room "general"
	mu.Lock()
	clients[conn] = &Client{
		conn:     conn,
		username: username,
		room:     "general",
	}
	mu.Unlock()

	// Step 4 — announce they joined
	broadcast <- message{
		sender:     conn,
		text:       fmt.Sprintf("*** %s joined the chat ***\n", username),
		senderRoom: "general",
	}

	// Step 5 — main read loop
	for {
		n, err := conn.Read(buf)
		if err != nil {
			// announce they left
			mu.Lock()
			currentRoom := clients[conn].room
			mu.Unlock()

			broadcast <- message{
				sender:     conn,
				text:       fmt.Sprintf("*** %s left the chat ***\n", username),
				senderRoom: currentRoom,
			}
			return
		}

		text := strings.TrimSpace(string(buf[:n]))

		// Step 6 — check if it's a /join command
		if strings.HasPrefix(text, "/join ") {
			newRoom := strings.TrimPrefix(text, "/join ")

			mu.Lock()
			clients[conn].room = newRoom
			mu.Unlock()

			// send history to the client
			history := getHistory(newRoom)
			if len(history) > 0 {
				conn.Write([]byte("--- last messages ---\n"))
				for _, m := range history {
					conn.Write([]byte(m))
				}
			}
			conn.Write([]byte("--- end of history  ---\n"))

			conn.Write([]byte("*** you joined " + newRoom + " ***\n"))
			continue
		}

		// Step 6b — check if it's a /msg command
		if strings.HasPrefix(text, "/msg ") {
			parts := strings.SplitN(strings.TrimPrefix(text, "/msg "), " ", 2)
			if len(parts) < 2 {
				conn.Write([]byte("*** Usage: /msg <username> <message> ***\n"))
				continue
			}

			targetUsername := parts[0]
			privateText := parts[1]

			mu.Lock()
			var targetConn net.Conn
			for c, client := range clients {
				if client.username == targetUsername {
					targetConn = c
					break
				}
			}
			mu.Unlock()

			if targetConn == nil {
				conn.Write([]byte("*** User " + targetUsername + " not found ***\n"))
			} else {
				targetConn.Write([]byte(fmt.Sprintf("[PM from %s]: %s\n", username, privateText)))
				conn.Write([]byte(fmt.Sprintf("[PM to %s]: %s\n", targetUsername, privateText)))
			}
			continue
		}

		// Step 7 — normal message, broadcast to room
		mu.Lock()
		currentRoom := clients[conn].room
		mu.Unlock()

		msg := fmt.Sprintf("[%s]: %s\n", username, text)
		broadcast <- message{
			sender:     conn,
			text:       msg,
			senderRoom: currentRoom,
		}
	}

}

func broadcaster() {
	for {
		msg := <-broadcast
		mu.Lock()

		// if _, exists := rooms[msg.senderRoom]; !exists {
		// 	rooms[msg.senderRoom] = NewQueue[string](20)
		// }
		// rooms[msg.senderRoom].Enqueue(msg.text)

		saveMessage(msg.senderRoom, msg.text)
		publishMessage(msg.senderRoom, msg.text)

		for conn, client := range clients {
			if conn != msg.sender && client.room == msg.senderRoom {
				conn.Write([]byte(msg.text))
			}
		}

		mu.Unlock()
	}
}
