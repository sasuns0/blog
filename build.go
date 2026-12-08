package main

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/yuin/goldmark"
)

const (
	postsDir     = "posts"
	templatesDir = "templates"
	staticDir    = "static"
	outDir       = "public"
)

type Post struct {
	Slug  string
	Title string
	Date  time.Time
	Body  template.HTML
}

// page is what every template receives. Base is the URL prefix the site is
// served under ("" locally, "/blog" on GitHub Pages); templates must put it
// in front of every link.
type page struct {
	Base  string
	Posts []Post
	Post  Post
}

// build regenerates the whole site into out: an index page, one
// posts/<slug>/index.html per post, and a copy of static/.
func build(out, base string) error {
	tmpl, err := template.ParseGlob(filepath.Join(templatesDir, "*.html"))
	if err != nil {
		return err
	}
	posts, err := loadPosts()
	if err != nil {
		return err
	}

	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.CopyFS(filepath.Join(out, "static"), os.DirFS(staticDir)); err != nil {
		return err
	}

	if err := writePage(tmpl, "index.html", filepath.Join(out, "index.html"), page{Base: base, Posts: posts}); err != nil {
		return err
	}
	for _, p := range posts {
		path := filepath.Join(out, "posts", p.Slug, "index.html")
		if err := writePage(tmpl, "post.html", path, page{Base: base, Post: p}); err != nil {
			return err
		}
	}
	return nil
}

func writePage(tmpl *template.Template, name, path string, data page) error {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// loadPosts reads every posts/*.md file, newest first.
func loadPosts() ([]Post, error) {
	paths, err := filepath.Glob(filepath.Join(postsDir, "*.md"))
	if err != nil {
		return nil, err
	}
	var posts []Post
	for _, path := range paths {
		p, err := loadPost(path)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	sort.Slice(posts, func(i, j int) bool { return posts[i].Date.After(posts[j].Date) })
	return posts, nil
}

// loadPost reads a file named like 2026-12-08-my-post.md. The date and slug
// come from the file name; the title comes from a leading "# " heading.
func loadPost(path string) (Post, error) {
	name := strings.TrimSuffix(filepath.Base(path), ".md")
	if len(name) < 12 || name[10] != '-' {
		return Post{}, fmt.Errorf("%s: name must look like 2026-12-08-my-post.md", path)
	}
	date, err := time.Parse("2006-01-02", name[:10])
	if err != nil {
		return Post{}, fmt.Errorf("%s: bad date: %w", path, err)
	}
	slug := name[11:]

	src, err := os.ReadFile(path)
	if err != nil {
		return Post{}, err
	}

	title := slug
	if first, rest, _ := strings.Cut(string(src), "\n"); strings.HasPrefix(first, "# ") {
		title = strings.TrimSpace(strings.TrimPrefix(first, "# "))
		src = []byte(rest)
	}

	var buf bytes.Buffer
	if err := goldmark.Convert(src, &buf); err != nil {
		return Post{}, fmt.Errorf("%s: %w", path, err)
	}
	return Post{Slug: slug, Title: title, Date: date, Body: template.HTML(buf.String())}, nil
}
