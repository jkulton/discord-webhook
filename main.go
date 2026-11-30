package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
)

func main() {
	var webhookURL string
	var content string

	flag.StringVar(&webhookURL, "webhook-url", "", "URL for messaging webhook")
	flag.StringVar(&content, "content", "", "Content for message")
	flag.Parse()

	if webhookURL == "" {
		fmt.Println("webhook-url cannot be empty")
		os.Exit(1)
	}

	jsonStr, err := json.Marshal(map[string]string{"content": content})
	if err != nil {
		fmt.Printf("Encoding message failed: %s\n", err)
		os.Exit(1)
	}

	resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(jsonStr))
	if err != nil {
		fmt.Printf("Request failed: %s\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		fmt.Printf("Request rejected: %s\n", resp.Status)
		os.Exit(1)
	}
}
