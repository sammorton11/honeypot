package geoip

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Location struct {
	Country string
	City    string
}

// Lookup is the function used to resolve an IP to a location.
// It's a variable so tests can swap it out without hitting the real API.
var Lookup = defaultLookup

var client = &http.Client{Timeout: 2 * time.Second}

type apiResponse struct {
	Status  string `json:"status"`
	Country string `json:"country"`
	City    string `json:"city"`
}

func defaultLookup(ip string) Location {
	url := fmt.Sprintf("http://ip-api.com/json/%s?fields=status,country,city", ip)
	resp, err := client.Get(url)
	if err != nil {
		return Location{}
	}
	defer resp.Body.Close()

	var result apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Location{}
	}
	if result.Status != "success" {
		// Private IPs, invalid IPs, or rate limit hit all return "fail"
		return Location{}
	}
	return Location{Country: result.Country, City: result.City}
}
