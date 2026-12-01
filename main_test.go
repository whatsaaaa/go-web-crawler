package main

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
)

// fakeSite is a small website served by httptest.Server. It counts how many
// times each path was requested, so a test can check that no page was
// fetched twice.
type fakeSite struct {
	server *httptest.Server

	mu   sync.Mutex
	hits map[string]int
}

// newFakeSite serves each path in pages with its HTML body. Any other path
// returns 404. The server is closed when the test ends.
func newFakeSite(t *testing.T, pages map[string]string) *fakeSite {
	t.Helper()
	site := &fakeSite{hits: make(map[string]int)}
	mux := http.NewServeMux()
	for path, body := range pages {
		// "{$}" makes "/" match only the root, not every path.
		pattern := path
		if path == "/" {
			pattern = "/{$}"
		}
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			// The handler runs on a server goroutine, so guard the counter.
			site.mu.Lock()
			site.hits[r.URL.Path]++
			site.mu.Unlock()
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(body))
		})
	}
	site.server = httptest.NewServer(mux)
	t.Cleanup(site.server.Close)
	return site
}

// url returns the absolute URL of path on this site.
func (s *fakeSite) url(path string) string {
	return s.server.URL + path
}

// hitCount returns how many times path was requested.
func (s *fakeSite) hitCount(path string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hits[path]
}

// assertVisited fails the test unless visited holds exactly the URLs in want.
func assertVisited(t *testing.T, visited map[string]bool, want ...string) {
	t.Helper()
	got := slices.Sorted(maps.Keys(visited))
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("visited = %v, want %v", got, want)
	}
}

// TestCrawlCycle checks that a link cycle (A links to B, B links back to A)
// does not loop forever: each page is visited and fetched exactly once.
func TestCrawlCycle(t *testing.T) {
	site := newFakeSite(t, map[string]string{
		"/":  `<html><body><a href="/b">to B</a></body></html>`,
		"/b": `<html><body><a href="/">back to A</a></body></html>`,
	})

	visited := make(map[string]bool)
	Crawl(site.url("/"), 10, httpFetcher{}, visited)

	assertVisited(t, visited, site.url("/"), site.url("/b"))
	for _, path := range []string{"/", "/b"} {
		if n := site.hitCount(path); n != 1 {
			t.Errorf("%s fetched %d times, want 1", path, n)
		}
	}
}

// TestCrawlSkipsOtherHost checks that a link to another host is not
// followed. The second httptest server listens on a different port, so its
// host differs from the first one's.
func TestCrawlSkipsOtherHost(t *testing.T) {
	other := newFakeSite(t, map[string]string{
		"/": `<html><body>another site</body></html>`,
	})
	site := newFakeSite(t, map[string]string{
		"/": `<html><body><a href="` + other.url("/") + `">elsewhere</a></body></html>`,
	})

	visited := make(map[string]bool)
	Crawl(site.url("/"), 10, httpFetcher{}, visited)

	assertVisited(t, visited, site.url("/"))
	if n := other.hitCount("/"); n != 0 {
		t.Errorf("other host fetched %d times, want 0", n)
	}
}

// TestCrawlStopsAtDepth checks that a chain of links longer than the depth
// limit stops at the limit. With depth 2 the crawler visits the start page
// and the page it links to, but not the pages further down the chain.
func TestCrawlStopsAtDepth(t *testing.T) {
	site := newFakeSite(t, map[string]string{
		"/":  `<html><body><a href="/2">next</a></body></html>`,
		"/2": `<html><body><a href="/3">next</a></body></html>`,
		"/3": `<html><body><a href="/4">next</a></body></html>`,
		"/4": `<html><body>end of the chain</body></html>`,
	})

	visited := make(map[string]bool)
	Crawl(site.url("/"), 2, httpFetcher{}, visited)

	assertVisited(t, visited, site.url("/"), site.url("/2"))
	for _, path := range []string{"/3", "/4"} {
		if n := site.hitCount(path); n != 0 {
			t.Errorf("%s fetched %d times, want 0", path, n)
		}
	}
}
