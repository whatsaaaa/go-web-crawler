package main

import (
	"log"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

func isHttpOrHttps(u *url.URL) bool {
	return u != nil && (u.Scheme == "http" || u.Scheme == "https")
}

func main() {
	visited := make(map[string]bool)
	page, _ := url.Parse("https://whatsaaaa.github.io/")
	visited[page.String()] = true
	resp, err := http.Get(page.String())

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

			resolvedRef := page.ResolveReference(ref)

			if resolvedRef.Host != page.Host {
				continue
			}

			if !isHttpOrHttps(resolvedRef) {
				continue
			}

			found = append(found, resolvedRef)
		}
	}

	log.Println("Found: ", found)
	log.Println("Visited: ", visited)
}
