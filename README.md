<img src="./.github/assets/readme-header.svg" alt="whatsaaaa" width="100%" />

# go-web-crawler

[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](./LICENSE)

A web crawler in Go, built as a learning project

The goal is a broken-link checker for <https://whatsaaaa.github.io/>: it crawls the site and
reports every dead link. The code is written by hand, one stage at a time, following the plan below.

It only ever crawls my own sites or a local test server, never random websites.

## Run it

Needs Go 1.26 or later.

```sh
go run .              # run the program (it does nothing until stage 1)
go test ./...         # run the tests
go test -race ./...   # run the tests with the race detector
go vet ./...          # check for common mistakes
```

## The plan

### Stage 1: one page at a time

Covers modules, structs, error handling, maps and tests.

- [ ] Fetch a page with `net/http`
- [ ] Pull out its links with `golang.org/x/net/html`
- [ ] Resolve each link against the page URL with `net/url`
- [ ] Track visited pages in a map
- [ ] Stay on one domain
- [ ] Stop at a depth limit
- [ ] Test against a fake site served by `httptest.Server`

### Stage 2: concurrent

- [ ] A worker pool with goroutines, channels and a `sync.WaitGroup`
- [ ] A mutex around the visited set
- [ ] `context` for timeouts and cancelling
- [ ] Run `go test -race` from day one
- [ ] Know when the crawl is finished: this is the hard part (deadlocks, stopping too early)

### Stage 3: polite and useful

- [ ] Respect `robots.txt`
- [ ] Rate-limit each host
- [ ] Set a User-Agent
- [ ] Command-line flags
- [ ] Results as JSON

### Pitfalls to watch

Clean up every link before checking whether it was visited, or the same page is visited many
times:

- [ ] Relative links
- [ ] `#fragments`
- [ ] Trailing slashes
- [ ] Redirects

### Not in the first version

- Pages that need JavaScript to render
- Distributed crawling
- Persistent queues

### After a working version

- [ ] Read through [Colly](https://github.com/gocolly/colly) and compare how it solves the same
      problems

## License

[MIT](./LICENSE)
