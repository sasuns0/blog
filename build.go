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
	"go.yaml.in/yaml/v3"
)

const (
	templatesDir = "templates"
	staticDir    = "static"
	outDir       = "public"
	homeLimit    = 5 // entries per section on the home page
)

// section is a folder of Markdown entries. Dir is both the source folder
// and the URL path it's published under.
type section struct {
	Dir   string
	Title string
}

var sections = []section{
	{Dir: "posts", Title: "Posts"},
	{Dir: "books", Title: "Books"},
}

// Entry is one rendered Markdown file. Author and Rating come from front
// matter and are only expected on books.
type Entry struct {
	Section section
	Slug    string
	Title   string
	Author  string
	Rating  int
	Date    time.Time
	Body    template.HTML
}

// list is one section's entries as shown on a page. More is set when the
// list was cut short (on the home page) so the template can link to the rest.
type list struct {
	Section section
	Entries []Entry
	More    bool
}

// page is what every template receives. Base is the URL prefix the site is
// served under ("" locally, "/blog" on GitHub Pages); templates must put it
// in front of every link.
type page struct {
	Base     string
	Title    string    // <title> of the page
	Sections []section // for the nav
	Lists    []list    // home and section pages
	Entry    Entry     // entry pages
}

// build regenerates the whole site into out: the home page, an index page
// per section, one <section>/<slug>/index.html per entry, and a copy of
// static/.
func build(out, base string) error {
	tmpl, err := template.ParseGlob(filepath.Join(templatesDir, "*.html"))
	if err != nil {
		return err
	}
	loaded := make([][]Entry, len(sections))
	for i, s := range sections {
		if loaded[i], err = loadEntries(s); err != nil {
			return err
		}
	}

	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.CopyFS(filepath.Join(out, "static"), os.DirFS(staticDir)); err != nil {
		return err
	}

	var home []list
	for i, s := range sections {
		all := loaded[i]
		dir := filepath.Join(out, s.Dir)

		idx := page{Base: base, Title: s.Title, Sections: sections, Lists: []list{{Section: s, Entries: all}}}
		if err := writePage(tmpl, "index.html", filepath.Join(dir, "index.html"), idx); err != nil {
			return err
		}
		for _, e := range all {
			p := page{Base: base, Title: e.Title, Sections: sections, Entry: e}
			if err := writePage(tmpl, "entry.html", filepath.Join(dir, e.Slug, "index.html"), p); err != nil {
				return err
			}
		}

		n := min(len(all), homeLimit)
		home = append(home, list{Section: s, Entries: all[:n], More: len(all) > n})
	}
	return writePage(tmpl, "index.html", filepath.Join(out, "index.html"),
		page{Base: base, Title: "Blog", Sections: sections, Lists: home})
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

// loadEntries reads every <section>/*.md file, newest first.
func loadEntries(s section) ([]Entry, error) {
	paths, err := filepath.Glob(filepath.Join(s.Dir, "*.md"))
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for _, path := range paths {
		e, err := loadEntry(s, path)
		if err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Date.After(entries[j].Date) })
	return entries, nil
}

// frontMatter is the optional YAML block between "---" lines at the top of
// an entry.
type frontMatter struct {
	Title  string `yaml:"title"`
	Author string `yaml:"author"`
	Rating int    `yaml:"rating"`
}

// loadEntry reads a file named like 2026-12-08-my-post.md. The date and slug
// come from the file name. The title comes from front matter, else from a
// leading "# " heading, else the slug.
func loadEntry(s section, path string) (Entry, error) {
	name := strings.TrimSuffix(filepath.Base(path), ".md")
	if len(name) < 12 || name[10] != '-' {
		return Entry{}, fmt.Errorf("%s: name must look like 2026-12-08-my-post.md", path)
	}
	date, err := time.Parse("2006-01-02", name[:10])
	if err != nil {
		return Entry{}, fmt.Errorf("%s: bad date: %w", path, err)
	}
	slug := name[11:]

	src, err := os.ReadFile(path)
	if err != nil {
		return Entry{}, err
	}
	text := string(src)

	var fm frontMatter
	if rest, ok := strings.CutPrefix(text, "---\n"); ok {
		// The leading "\n" lets an empty block ("---\n---\n") match too.
		head, body, found := strings.Cut("\n"+rest, "\n---\n")
		if !found {
			return Entry{}, fmt.Errorf("%s: front matter has no closing ---", path)
		}
		if err := yaml.Unmarshal([]byte(head), &fm); err != nil {
			return Entry{}, fmt.Errorf("%s: front matter: %w", path, err)
		}
		if fm.Rating < 0 || fm.Rating > 5 {
			return Entry{}, fmt.Errorf("%s: rating must be 1-5, got %d", path, fm.Rating)
		}
		text = body
	}

	title := fm.Title
	text = strings.TrimLeft(text, "\n")
	if first, rest, _ := strings.Cut(text, "\n"); title == "" && strings.HasPrefix(first, "# ") {
		title = strings.TrimSpace(strings.TrimPrefix(first, "# "))
		text = rest
	}
	if title == "" {
		title = slug
	}

	var buf bytes.Buffer
	if err := goldmark.Convert([]byte(text), &buf); err != nil {
		return Entry{}, fmt.Errorf("%s: %w", path, err)
	}
	return Entry{
		Section: s, Slug: slug, Title: title, Author: fm.Author, Rating: fm.Rating,
		Date: date, Body: template.HTML(buf.String()),
	}, nil
}

// Stars renders Rating as "★★★★☆", or "" when there's no rating.
func (e Entry) Stars() string {
	if e.Rating == 0 {
		return ""
	}
	return strings.Repeat("★", e.Rating) + strings.Repeat("☆", 5-e.Rating)
}
