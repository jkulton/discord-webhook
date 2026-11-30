package main

import (
	"bytes"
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

	jsonStr := []byte(fmt.Sprintf("{\"content\":\"%s\"}", content))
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
