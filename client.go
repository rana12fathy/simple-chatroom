package main

import (
	"bufio"
	"fmt"
	"net/rpc"
	"os"
	"strings"
)

func main() {
	
	client, err := rpc.Dial("tcp", "localhost:1234")
	if err != nil {
		fmt.Println("Error connecting to server:", err)
		return
	}
	defer client.Close()

	
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Println("Connected to chatroom. Type messages below:")
	fmt.Println("Type 'exit' to leave.")

	for {
		fmt.Print("> ")
		msg, _ := reader.ReadString('\n')
		msg = strings.TrimSpace(msg)

		if msg == "exit" {
			fmt.Println("Exiting chat...")
			break
		}

		
		fullMsg := fmt.Sprintf("%s: %s", name, msg)

		var history []string
		err = client.Call("ChatServer.SendMessage", fullMsg, &history)
		if err != nil {
			fmt.Println("Server error:", err)
			break
		}

		fmt.Println("\n--- Chat History ---")
		for _, m := range history {
			fmt.Println(m)
		}
		fmt.Println("--------------------")
	}
}
