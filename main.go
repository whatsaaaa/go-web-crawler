package main

import (
	"log"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

func main() {
	resp, err := http.Get("https://whatsaaaa.github.io/")

	if err != nil {
		// handle error
	}

	defer resp.Body.Close()
	doc, err := html.Parse(resp.Body)

	if err != nil {
		// handle error
	}

	var found []*url.URL
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "a" {
			continue
		}
		for _, a := range n.Attr {
			if a.Key != "href" {
				continue
			}
			ref, err := url.Parse(strings.TrimSpace(a.Val))
			if err != nil {
				continue // malformed href: skip it
			}
			found = append(found, ref)
		}
	}

	log.Println("Found: ", found)
}
