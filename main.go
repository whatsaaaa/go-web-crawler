package main

import (
	"log"
	"net/http"
)

func main() {
	resp, err := http.Get("https://whatsaaaa.github.io/")

	log.Println("Response: ", resp)
	log.Println("Error: ", err)
}
