package main

import (
	"io"
	"log"
	"net/http"
)

func main() {
	log.Print("Hello, world!")

	url := "https://google.com"
	req, err := http.NewRequest(http.MethodGet, url, nil)

	if err != nil {
		log.Printf("Got an error with httpreq: %q", err.Error())
		return
	}

	client := http.Client{}
	resp, err := client.Do(req)
	defer resp.Body.Close()
	if err != nil {
		log.Printf("Something get wrong: %q", err.Error())
		return
	}

	log.Printf("Got a result from %s with status %q", url, resp.Status)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Body read error: %q", err.Error())
	}
	log.Printf("Body: %.40q...stripped", string(body))
}
