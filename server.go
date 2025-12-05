package main

import (
	"fmt"
	"log"
	"net"
	"net/rpc"
	"sync"
)

type Client struct {
	ID   int
	Name string
	Ch   chan string
}

type ChatRoom struct {
	mutex   sync.Mutex
	clients map[int]*Client
	nextID  int
}

type MsgArgs struct {
	SenderID int
	Content  string
}

// Join registers a new client and notifies others.
func (cr *ChatRoom) Join(name string, reply *int) error {
	cr.mutex.Lock()
	defer cr.mutex.Unlock()

	id := cr.nextID
	cr.nextID++

	client := &Client{
		ID:   id,
		Name: name,
		Ch:   make(chan string, 10), // Buffered channel to prevent blocking
	}
	cr.clients[id] = client
	*reply = id

	fmt.Printf("Client joined: %s (ID: %d)\n", name, id)

	// Notify other clients
	joinMsg := fmt.Sprintf("User %s joined", name)
	for _, c := range cr.clients {
		if c.ID != id {
			select {
			case c.Ch <- joinMsg:
			default:
				// Drop message if client is too slow
			}
		}
	}

	return nil
}

// SendMessage broadcasts a message to all other clients.
func (cr *ChatRoom) SendMessage(args MsgArgs, reply *bool) error {
	cr.mutex.Lock()
	defer cr.mutex.Unlock()

	sender, ok := cr.clients[args.SenderID]
	if !ok {
		return fmt.Errorf("client not found")
	}

	fullMsg := fmt.Sprintf("%s: %s", sender.Name, args.Content)
	fmt.Println(fullMsg)

	for _, c := range cr.clients {
		if c.ID != args.SenderID {
			select {
			case c.Ch <- fullMsg:
			default:
				// Drop message if client is too slow
			}
		}
	}

	*reply = true
	return nil
}

// ReceiveMessage blocks until a message is available for the client.
func (cr *ChatRoom) ReceiveMessage(id int, reply *string) error {
	// We need to look up the client channel, but we shouldn't hold the lock while waiting
	cr.mutex.Lock()
	client, ok := cr.clients[id]
	cr.mutex.Unlock()

	if !ok {
		return fmt.Errorf("client not found")
	}

	// Block until a message is received
	*reply = <-client.Ch
	return nil
}

func main() {
	chatRoom := &ChatRoom{
		clients: make(map[int]*Client),
		nextID:  1,
	}
	err := rpc.Register(chatRoom)
	if err != nil {
		log.Fatalf("Failed to register RPC: %v", err)
	}

	port := ":12345"
	listener, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Listen error: %v", err)
	}
	defer listener.Close()

	fmt.Printf("Chat server running on port %s\n", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Accept error: %v", err)
			continue
		}

		go rpc.ServeConn(conn)
	}
}
