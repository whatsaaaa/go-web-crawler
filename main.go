package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"golang.org/x/net/html"
)

type Fetcher interface {
	// Fetch returns the body of URL and a slice of URLs found on that page.
	Fetch(url string) (body string, urls []*url.URL, err error)
}

func Crawl(url string, depth int, fetcher Fetcher, visited map[string]bool) {
	if depth <= 0 {
		return
	}
	if visited[url] {
		return
	}
	visited[url] = true
	_, urls, err := fetcher.Fetch(url)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, u := range urls {
		Crawl(u.String(), depth-1, fetcher, visited)
	}
}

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

type httpFetcher struct{}

func (httpFetcher) Fetch(rawURL string) (string, []*url.URL, error) {
	page, err := url.Parse(rawURL)
	if err != nil {
		return "", nil, err
	}
	body, err := fetchPage(rawURL)
	if err != nil {
		return "", nil, err
	}
	urls, err := parseHtml(page, body)
	if err != nil {
		return "", nil, err
	}
	return string(body), urls, nil
}

func main() {
	visited := make(map[string]bool)

	Crawl("https://whatsaaaa.github.io/", 4, httpFetcher{}, visited)

	fmt.Println("Visited: ", visited)
}
