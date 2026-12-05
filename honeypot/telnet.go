package main

import (
	"fmt"
	"log"
	"net"
	"strings"
)

const TELNET_BANNER = "WELCOME ADMIN\r\n"

func telnetHandler(c net.Conn, url string) {
	buf := make([]byte, 1024)
	botOutputs := []string{}

	// Throw away IAC negotiation bytes sent automatically on connect
	_, err := read(c, buf)
	if err != nil {
		log.Println("Connection dropped or idled out: ", err)
		return
	}

	_, err = c.Write([]byte("Username:\n"))
	if err != nil {
		log.Println(fmt.Errorf("Error writing prompt: %w\n", err))
	}
	n, err := read(c, buf)
	if err != nil {
		log.Println("Connection dropped or idled out: ", err)
		return
	}
	botOutputs = append(botOutputs, sanitizeMessage(buf[:n]))

	_, err = c.Write([]byte("Password:\n"))
	if err != nil {
		log.Println(fmt.Errorf("Error writing prompt: %w\n", err))
	}
	n, err = read(c, buf)
	if err != nil {
		log.Println("Connection dropped or idled out: ", err)
		return
	}
	botOutputs = append(botOutputs, sanitizeMessage(buf[:n]))

	err = sendAttempt(url, c.RemoteAddr().String(), c.RemoteAddr().Network(), "telnet", strings.Join(botOutputs, " "))
	if err != nil {
		log.Println(fmt.Errorf("Error sending attempt: %w\n", err))
		return
	}

	tarpit(c)

	if err = c.Close(); err != nil {
		fmt.Println("Error closing connection", err)
	}
}
