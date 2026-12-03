package models

import "time"

type Attempt struct {
	ID        int       `json:"id"`
	Address   string    `json:"address"`
	Network   string    `json:"network"`
	Protocol  string    `json:"protocol"`
	Message   string    `json:"message"`
	Country   string    `json:"country"`
	City      string    `json:"city"`
	CreatedAt time.Time `json:"created_at"`
}
