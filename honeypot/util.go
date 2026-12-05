package main

import (
	"log"
	"net"
	"strings"
	"time"
)

func read(c net.Conn, buf []byte) (int, error) {
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	return c.Read(buf)
}

func sanitizeMessage(message []byte) string {
	return strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' {
			return '_'
		}
		return r
	}, string(message))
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
