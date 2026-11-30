package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"
)

func main() {
	var webhookURL string
	var content string
	var timeout time.Duration

	flag.StringVar(&webhookURL, "webhook-url", "", "URL for messaging webhook")
	flag.StringVar(&content, "content", "", "Content for message")
	flag.DurationVar(&timeout, "timeout", 10*time.Second, "Time limit for the request, such as 500ms or 30s")
	flag.Parse()

	if webhookURL == "" {
		fmt.Println("webhook-url cannot be empty")
		os.Exit(1)
	}

	if timeout <= 0 {
		fmt.Println("timeout must be greater than zero")
		os.Exit(1)
	}

	jsonStr, err := json.Marshal(map[string]string{"content": content})
	if err != nil {
		fmt.Printf("Encoding message failed: %s\n", err)
		os.Exit(1)
	}

	client := &http.Client{Timeout: timeout}
	resp, err := client.Post(webhookURL, "application/json", bytes.NewBuffer(jsonStr))
	if err != nil {
		fmt.Printf("Request failed: %s\n", redactURL(err))
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		fmt.Printf("Request rejected: %s\n", resp.Status)
		os.Exit(1)
	}
}

// redactURL strips the webhook URL, which contains a secret token, from err.
func redactURL(err error) error {
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		return err
	}
	// Parse errors can quote pieces of the URL in the underlying error too.
	if urlErr.Op == "parse" {
		return errors.New("invalid webhook URL")
	}
	return urlErr.Err
}
