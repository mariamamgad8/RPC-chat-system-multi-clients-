package main

import (
	"bufio"
	"fmt"
	"log"
	"net/rpc"
	"os"
	"strings"
)

type MsgArgs struct {
	SenderID int
	Content  string
}

func receiveMessages(client *rpc.Client, id int) {
	for {
		var message string
		err := client.Call("ChatRoom.ReceiveMessage", id, &message)
		if err != nil {
			log.Printf("Receive error: %v", err)
			return
		}
		fmt.Println(message)
	}
}

func main() {
	serverAddress := "localhost:12345"
	client, err := rpc.Dial("tcp", serverAddress)
	if err != nil {
		log.Fatalf("Failed to dial server: %v", err)
	}
	defer client.Close()

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter your name: ")
	name, err := reader.ReadString('\n')
	if err != nil {
		log.Fatalf("Failed to read name: %v", err)
	}
	name = strings.TrimSpace(name)

	var id int
	err = client.Call("ChatRoom.Join", name, &id)
	if err != nil {
		log.Fatalf("Failed to join chat: %v", err)
	}

	fmt.Printf("Welcome %s! You've joined the chat with ID %d.\n", name, id)

	// Start receiving messages in a separate goroutine
	go receiveMessages(client, id)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("Read error: %v", err)
			continue
		}

		message = strings.TrimSpace(message)

		if message == "exit" {
			break
		}
		if message == "" {
			continue
		}

		args := MsgArgs{
			SenderID: id,
			Content:  message,
		}
		var reply bool
		err = client.Call("ChatRoom.SendMessage", args, &reply)
		if err != nil {
			log.Printf("RPC call failed: %v", err)
			break
		}
	}

	fmt.Println("Client shut down.")
}
