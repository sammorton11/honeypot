package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 5 * time.Second}

type Attempt struct {
	Address string `json:"address"`
	Network string `json:"network"`
	Message string `json:"message"`
}

func main() {
	apiUrl := os.Getenv("API_URL")
	if apiUrl == "" {
		log.Fatal("API url env variable must be set")
	}
	apiUrl = strings.TrimSuffix(apiUrl, "/")
	url := fmt.Sprintf("%s/api/attempt", apiUrl)

	listener, err := net.Listen("tcp", ":2222")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("honeypot listening on :2222")
	fmt.Println("try: nc localhost 2222")


	var semaphore = make(chan struct{}, 100) // max 100 concurrent connection at a time

	// Forever loop that creates tcp connections with clients
	for {
		c, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection", err)
			continue
		}

		clientAddress := c.RemoteAddr().String()
		clientNetworkType := c.RemoteAddr().Network()

		// fake SSH banner to bait attackers
		_, err = c.Write([]byte("SSH-2.0-OpenSSH_7.4\r\n"))
		if err != nil {
			log.Println(fmt.Errorf("Error writing banner to connection: %w\n", err))
		}

		// launch connections in a go routine -- so we can have more than one connection
		semaphore <- struct {}{}
		go func() {
			defer func() { <-semaphore }()
			handleConnection(c, clientAddress, clientNetworkType, url)
		}()
	}
}

func tarpit(c net.Conn) {
	for i := range 10 {
		_, err := c.Write([]byte("Loading...\r\n"))
		if err != nil {
			log.Println("Tarpit Error:", err)
			break
		}
		time.Sleep(time.Duration(i) * time.Second)
	}
}

func sanitizeMessage(message []byte) string {
	return strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' {
			return '_' // replace with underscore
		}
		return r
	}, string(message))
}


func handleConnection(c net.Conn, userAddr, userNetwork, url string) {
	// buffer to read whatever they send (login attempts, etc)
	buf := make([]byte, 1024)

	for {
		// Only drop them if they idle for more than 5 seconds without sending data
		c.SetReadDeadline(time.Now().Add(5 * time.Second))

		// read data from the connection into the buffer
		n, err := c.Read(buf)
		if err != nil {
			log.Println("Connection dropped or idled out: ", err)
			break
		}

		// Create message slice from buffer
		message := buf[:n]

		// Remove any '\n' or '\r' to prevent log injections
		safeMessage := sanitizeMessage(message)

		// Package data into an object
		attempt := Attempt{
			Address: userAddr,
			Network: userNetwork,
			Message: safeMessage,
		}

		// Send to proxy server to store in db
		err = sendAttempt(attempt, url)
		if err != nil {
			log.Println(fmt.Errorf("Error closing response body %w\n", err))
			return
		}

		// Clear the timeout so the tarpit can hold them without disconnecting
		c.SetDeadline(time.Time{})

		// Trap the attacker in a tarpit
		tarpit(c)
	}

	// Close the TCP connection
	err := c.Close()
	if err != nil {
		fmt.Println("Error closing connection", err)
	}
}

func sendAttempt(attempt Attempt, postUrl string) error {
	// Serialize
	jsonData, err := json.Marshal(attempt)
	if err != nil {
		return err
	}

	// Send over the wire to proxy server to store in db
	req, err := httpClient.Post(postUrl, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	return req.Body.Close()
}
