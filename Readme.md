# 🗨️ Go RPC Chatroom

This project is a simple **chatroom application** implemented in **Go** using **Remote Procedure Call (RPC)**.  
It allows multiple clients to connect to a single server, send messages, and view the full chat history shared among all connected users.

---

## 🎯 Project Overview

The chatroom consists of:
- **server.go** → Runs the main chat server that receives, stores, and shares messages.
- **client.go** → Connects to the server, sends messages, and displays the chat history.

Each client sends messages to the server using Go’s built-in `net/rpc` package.  
The server maintains all messages in memory and returns the updated chat history to each client.

---

## 🧠 Features

- Multiple clients can join the same chat session.
- The server keeps and shares the full chat history.
- Simple console-based interface.
- Thread-safe message handling using Go’s `sync.Mutex`.

---
## 📹 Demo Video
Watch a demo of the running application here: [MyVideo](https://drive.google.com/file/d/1y-q9FpU-oF_y6Znk73_MS2NE81h7i6n6/view?usp=sharing)


## 🚀 How to Run

### 1️⃣ Start the Server
```bash
go run server.go
### 1️⃣ Start the client
go run client.go