package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

const MAX_CONN = 100

func listen(port string, network string, banner string, handlerFunc func(conn net.Conn, url string)) {
	listener, err := net.Listen(network, port)
	if err != nil {
		log.Fatal(err)
	}
	createConnection(listener, banner, handlerFunc)
}

func createConnection(listener net.Listener, banner string, handlerFunc func(conn net.Conn, url string)) {
	trimmedURL := os.Getenv("API_URL")
	if trimmedURL == "" {
		log.Fatal("API url env variable must be set")
	}
	trimmedURL = strings.TrimSuffix(trimmedURL, "/")
	apiUrl := fmt.Sprintf("%s/api/attempt", trimmedURL)

	var semaphore = make(chan struct{}, MAX_CONN)

	for {
		c, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection", err)
			continue
		}

		_, err = c.Write([]byte(banner))
		if err != nil {
			log.Println(fmt.Errorf("Error writing banner to connection: %w\n", err))
		}

		semaphore <- struct{}{}
		go func() {
			defer func() { <-semaphore }()
			handlerFunc(c, apiUrl)
		}()
	}
}
