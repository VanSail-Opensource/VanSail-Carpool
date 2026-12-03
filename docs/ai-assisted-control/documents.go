// Package assistdocs serves the member guides shipped with this version of Carpool.
package assistdocs

import (
	"embed"
	"strings"
)

// Each guide starts with a level-one title, a blank line, then its one-line summary.
//
//go:embed *.md
var source embed.FS

// Info is the public index entry for a packaged guide.
type Info struct {
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
}

// Document includes the complete Markdown body of a guide.
type Document struct {
	Info
	Markdown string `json:"markdown"`
}

var index, documents = load()

func load() ([]Info, map[string]Document) {
	entries, err := source.ReadDir(".")
	if err != nil {
		panic(err) // Invalid embedded release bundle.
	}
	index := make([]Info, 0, len(entries))
	docs := make(map[string]Document, len(entries))
	for _, entry := range entries {
		body, err := source.ReadFile(entry.Name())
		if err != nil {
			panic(err)
		}
		markdown := string(body)
		heading, rest, _ := strings.Cut(markdown, "\n")
		title, ok := strings.CutPrefix(heading, "# ")
		summary, _, _ := strings.Cut(strings.TrimSpace(rest), "\n")
		if !ok || title == "" || summary == "" {
			panic("missing document title or summary in " + entry.Name())
		}
		info := Info{Slug: strings.TrimSuffix(entry.Name(), ".md"), Title: title, Summary: summary}
		index = append(index, info)
		docs[info.Slug] = Document{Info: info, Markdown: markdown}
	}
	return index, docs
}

// Index returns release guides in stable slug order.
func Index() []Info {
	return append([]Info(nil), index...)
}

// Lookup accepts exactly the slug published in the index.
func Lookup(slug string) (Document, bool) {
	doc, ok := documents[slug]
	return doc, ok
}
