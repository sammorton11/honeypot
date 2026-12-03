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

const SSH_BANNER = "SSH-2.0-OpenSSH_7.4\r\n"
const TELNET_BANNER = "WELCOME ADMIN\r\n"
const MAX_CONN = 100
var httpClient = &http.Client{Timeout: 5 * time.Second}

type Attempt struct {
	Address string `json:"address"`
	Network string `json:"network"`
	Message string `json:"message"`
	Protocol string `json:"protocol"`
}

func createConnection(listener net.Listener, banner string, handlerFunc func(conn net.Conn, url string)) {
	// Set up the API url
	trimmedURL := os.Getenv("API_URL")
	if trimmedURL == "" {
		log.Fatal("API url env variable must be set")
	}
	trimmedURL = strings.TrimSuffix(trimmedURL, "/")
	apiUrl := fmt.Sprintf("%s/api/attempt", trimmedURL)

	// max 100 concurrent connection at a time
	var semaphore = make(chan struct{}, MAX_CONN)

	// Forever loop that creates connections with clients
	for {
		c, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection", err)
			continue
		}

		// fake banner to bait attackers
		_, err = c.Write([]byte(banner))
		if err != nil {
			log.Println(fmt.Errorf("Error writing banner to connection: %w\n", err))
		}

		// launch connections in a go routine -- so we can have more than one connection
		semaphore <- struct{}{}
		go func() {
			defer func() { <-semaphore }()
			handlerFunc(c, apiUrl)
		}()
	}
}

func sshHandler(c net.Conn, url string) {
	buf := make([]byte, 1024)

	for {
		// read data from the connection into the buffer
		n, err := read(c, buf)
		if err != nil {
			log.Println(err)
			break
		}

		// Remove any '\n' or '\r' to prevent log injections
		safeMessage := sanitizeMessage(buf[:n])

		// attempt packaging and sending
		// Send to proxy server to store in db
		err = sendAttempt(url, c.RemoteAddr().String(), c.RemoteAddr().Network(), "ssh", safeMessage)
		if err != nil {
			log.Println(fmt.Errorf("Error closing response body %w\n", err))
			return
		}

		// Trap the attacker in a tarpit
		tarpit(c)
	}

	// Close the TCP connection
	err := c.Close()
	if err != nil {
		fmt.Println("Error closing connection", err)
	}
}
func telnetHandler(c net.Conn, url string) {
	buf := make([]byte, 1024)
	botOutputs := []string{}

	// Throw away IAC garbage
	_, err := read(c, buf)
	if err != nil {
		log.Println("Connection dropped or idled out: ", err)
		return
	}

	// USERNAME
	_, err = c.Write([]byte("Username:\n"))
	if err != nil {
		log.Println(fmt.Errorf("Error writing banner to connection: %w\n", err))
	}
	// read data from the connection into the buffer
	n, err := read(c, buf)
	if err != nil {
		log.Println("Connection dropped or idled out: ", err)
		return
	}

	// Create message
	message := sanitizeMessage(buf[:n])
	botOutputs = append(botOutputs, message)

	// PASSWORD
	_, err = c.Write([]byte("Password:\n"))
	if err != nil {
		log.Println(fmt.Errorf("Error writing banner to connection: %w\n", err))
	}
	// read data from the connection into the buffer
	n, err = read(c, buf)
	if err != nil {
		log.Println("Connection dropped or idled out: ", err)
		return
	}

	// Create message
	message = sanitizeMessage(buf[:n])
	botOutputs = append(botOutputs, message)

	fullResponseFromBot := strings.Join(botOutputs, " ")
	err = sendAttempt(url, c.RemoteAddr().String(), c.RemoteAddr().Network(), "telnet", fullResponseFromBot)
	if err != nil {
		log.Println(fmt.Errorf("Error closing response body %w\n", err))
		return
	}

	// Here is where the function for other sequences can go like true linux file system to see what the bots do etc.

	// Trap the attacker in a tarpit
	tarpit(c)

	// Close the connection
	err = c.Close()
	if err != nil {
		fmt.Println("Error closing connection", err)
	}
}

func listen(port string, network string, banner string, handlerFunc func(conn net.Conn, url string)) {
	listener, err := net.Listen(network, port)
	if err != nil {
		log.Fatal(err)
	}

	createConnection(listener, banner, handlerFunc)
}

func main() {
	go listen(":2222", "tcp", SSH_BANNER, sshHandler)
	go listen(":2323", "tcp", TELNET_BANNER, telnetHandler)
	select {}
}

func tarpit(c net.Conn) {
	c.SetDeadline(time.Time{})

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

func read(c net.Conn, buf []byte) (int, error) {
	// Only drop them if they idle for more than 5 seconds without sending data
	c.SetReadDeadline(time.Now().Add(5 * time.Second))

	// read data from the connection into the buffer
	n, err := c.Read(buf)
	if err != nil {
		return n, err
	}

	return n, nil
}

func sendAttempt(postUrl string, addr string, network string, protocol string, message string) error {
	attempt := Attempt{
		Address:  addr,
		Network:  network,
		Protocol: protocol,
		Message:  message,
	}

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
