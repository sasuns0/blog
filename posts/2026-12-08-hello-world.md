# Hello, world

This is the first post on my blog, written in **Markdown** and turned into
HTML by a small Go program.

## How it works

- Posts live in `posts/` as `YYYY-MM-DD-slug.md`
- `go run . serve` previews the site locally
- `go run . build` generates static HTML into `public/`

```go
fmt.Println("hello from a code block")
```
