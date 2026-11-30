package main

import (
	"io"
	"log"
	"net/http"
)

func main() {
	resp, err := http.Get("https://whatsaaaa.github.io/")

	if err != nil {
		// handle error
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)

	log.Println("Body:", body)
}
