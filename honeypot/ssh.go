package main

import (
	"fmt"
	"log"
	"net"
)

const SSH_BANNER = "SSH-2.0-OpenSSH_7.4\r\n"

func sshHandler(c net.Conn, url string) {
	buf := make([]byte, 1024)

	for {
		n, err := read(c, buf)
		if err != nil {
			log.Println(err)
			break
		}

		safeMessage := sanitizeMessage(buf[:n])

		err = sendAttempt(url, c.RemoteAddr().String(), c.RemoteAddr().Network(), "ssh", safeMessage)
		if err != nil {
			log.Println(fmt.Errorf("Error sending attempt: %w\n", err))
			return
		}

		tarpit(c)
	}

	if err := c.Close(); err != nil {
		fmt.Println("Error closing connection", err)
	}
}
