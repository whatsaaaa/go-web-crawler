package main

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/url"

	"golang.org/x/net/html"
)

func isHttpOrHttps(u *url.URL) bool {
	return u != nil && (u.Scheme == "http" || u.Scheme == "https")
}

func fetchPage(url string, c []byte) {
	res, err := http.Get(url)
	if err != nil {
		body := []byte("")
		c = body
		return
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		body = []byte("")
	}
	c = body
}

func getHref(t html.Token) (ok bool, href string) {
	for _, a := range t.Attr {
		if a.Key == "href" {
			url, _ := url.Parse(a.Val)
			if !isHttpOrHttps(url) {
				ok = false
				href = a.Val
				return ok, href
			}
			href = a.Val
			ok = true
		}
	}
	return ok, href
}

func parseHtml(page *url.URL, content []byte) ([]*url.URL, error) {
	z := html.NewTokenizer(bytes.NewReader(content))
	var found []*url.URL

	for {
		if z.Next() == html.ErrorToken {
			if z.Err() == io.EOF {
				return found, nil // end of document
			}
			return nil, z.Err()
		}
		t := z.Token()
		if t.Type == html.StartTagToken {
			// Skip script and style tags
			if t.Data == "javascript" || t.Data == "script" || t.Data == "style" {
				z.Next()
				continue
			}

			if t.Data == "a" {
				ok, href := getHref(t)
				if !ok {
					continue
				}

				ref, err := url.Parse(href)
				if err != nil {
					continue // skip malformed links
				}
				found = append(found, page.ResolveReference(ref))
			}
		}
	}
}

func main() {
	visited := make(map[string]bool)
	page, _ := url.Parse("https://whatsaaaa.github.io/")
	visited[page.String()] = true
	c := []byte("")

	fetchPage(page.String(), c)

	found, _ := parseHtml(page, c)

	log.Println("Found: ", found)
	log.Println("Visited: ", visited)
}
