package main

import (
	"fmt"
	"net"
	"log"
)

func main(){
	// Listen on TCP port 8080 on all interfaces.

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Print("Listerning on port 8080")

	for {
		conn , err := listener.Accept()

		if err != nil{
			log.Println("Error accepting connection: ", err)
			continue
		}
		fmt.Printf("new client connected")
		go handleConnection(conn)
		// conn.Close()
	}

	//defer listener.Close()
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	buf:= make([] byte , 1024)

	for {
		n, err := conn.Read(buf)

		if err != nil {
			log.Fatal("Error reading from connection: ", err)
			return
		}

		msg := string (buf[:n])

		fmt.Printf("Received message: %s\n", msg)
	}
}	