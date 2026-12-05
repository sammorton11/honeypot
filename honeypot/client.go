package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"
)

var httpClient = &http.Client{Timeout: 5 * time.Second}

type Attempt struct {
	Address  string `json:"address"`
	Network  string `json:"network"`
	Message  string `json:"message"`
	Protocol string `json:"protocol"`
}

func sendAttempt(postUrl string, addr string, network string, protocol string, message string) error {
	attempt := Attempt{
		Address:  addr,
		Network:  network,
		Protocol: protocol,
		Message:  message,
	}

	jsonData, err := json.Marshal(attempt)
	if err != nil {
		return err
	}

	req, err := httpClient.Post(postUrl, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	return req.Body.Close()
}
