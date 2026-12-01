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

func fetchPage(url string) ([]byte, error) {
	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return io.ReadAll(res.Body)
}

func getHref(t html.Token) (href string, ok bool) {
	for _, a := range t.Attr {
		if a.Key == "href" {
			return a.Val, true
		}
	}
	return "", false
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
				href, ok := getHref(t)
				if !ok {
					continue
				}

				ref, err := url.Parse(href)
				if err != nil {
					continue // skip malformed links
				}
				resolved := page.ResolveReference(ref)
				if !isHttpOrHttps(resolved) {
					continue
				}
				if resolved.Host != page.Host {
					continue
				}
				found = append(found, resolved)
			}
		}
	}
}

func main() {
	visited := make(map[string]bool)
	page, _ := url.Parse("https://whatsaaaa.github.io/")
	visited[page.String()] = true

	c, err := fetchPage(page.String())
	if err != nil {
		log.Fatal(err)
	}

	found, _ := parseHtml(page, c)

	log.Println("Found: ", found)
	log.Println("Visited: ", visited)
}
