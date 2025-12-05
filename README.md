# 💬 Simple Real-time Chat Room

A simple real-time chat room application built using **Go RPC (Remote Procedure Call)**.  
Multiple clients can connect to the server and broadcast messages to all other connected clients instantly.

---

## 🚀 Features

✅ **Real-time Broadcasting**: Messages are instantly delivered to all other connected clients using Go channels.
✅ **Concurrency**: Uses goroutines to handle multiple clients and message receiving simultaneously.
✅ **RPC Communication**: Client-Server communication is handled via Go's `net/rpc` package.
✅ **Buffered Channels**: Messages are handled via buffered channels to prevent blocking fast senders.
✅ **Graceful Exit**: Type `exit` to leave the chat.

---

## 🛠 Technologies Used

- **Go (Golang)**
- **net/rpc** package for remote procedure calls
- **sync.Mutex** for thread-safe client management
- **Goroutines & Channels** for concurrency and message message passing

---

## ⚙️ How It Works

### ✅ Server (`server.go`)

The server manages clients and message broadcasting:
- **Listening Port**: Runs on port `12345`.
- **Join**: Registers a new client and notifies others that a user has joined.
- **SendMessage**: Receives a message from a client and broadcasts it to all *other* clients.
- **ReceiveMessage**: Used by clients to wait for new messages (blocking call).

### ✅ Client (`client.go`)

The client connects to the server and handles user input:
- **Connection**: Dials the server at `localhost:12345`.
- **Join**: Calls the `Join` RPC method to register.
- **Receiving**: Runs a goroutine that calls `ReceiveMessage` in a loop to get updates.
- **Sending**: Reads user input and calls `SendMessage` to broadcast it.

---

## 📥 Installation & Usage

1. **Clone the repository**
   ```sh
   git clone <repository-url>
   cd simple-chat-room
   ```

2. **Run the Server**
   Open a terminal and run:
   ```sh
   go run server.go
   ```
   *Output:* `Chat server running on port :12345`

3. **Run Clients**
   Open one or more **new** terminal windows and run:
   ```sh
   go run client.go
   ```
   - Enter your name when prompted.
   - Start chatting! Messages will appear in other client windows.

4. **Exit**
   - Type `exit` and press Enter to leave the chat.

---

## 📝 Data Structures

```go
type Client struct {
	ID   int
	Name string
	Ch   chan string // Channel for receiving messages
}

type MsgArgs struct {
    SenderID int
    Content  string
}
```
