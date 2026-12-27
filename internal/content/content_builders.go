package content

import (
	"bytes"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"new-portfolio/internal/models"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

func sortEntries(entries []*models.Entry) {
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].PublishedAt.After(entries[j].PublishedAt)
	})
}

func sortBooks(books []models.BookReview) {
	sort.Slice(books, func(i, j int) bool {
		return books[i].FinishedAt.After(books[j].FinishedAt)
	})
}

// summary is for SEO purposes and not reflected in the wesbite.
func newEntry(section, slug, title, summary string, publishedAt time.Time, tags []string) *models.Entry {
	body, readTime, toc, err := mdFileToHtml(filepath.Join("./ui/mds/", section, slug+".md"))
	if err != nil {
		panic(err)
	}

	return &models.Entry{
		Slug:        slug,
		Title:       title,
		Summary:     summary,
		BodyHTML:    body,
		TOC:         toc,
		Section:     section,
		PublishedAt: publishedAt,
		ReadTime:    readTime,
		Tags:        tags,
		// Comments: ,
	}
}

func newBookReview(title, slug, author, finishedAt string, rating int) models.BookReview {
	body, readTime, toc, err := mdFileToHtml(filepath.Join("./ui/mds/", "books", slug+".md"))
	if err != nil {
		panic(err)
	}

	t, _ := time.Parse("2006-01-02", finishedAt)
	if rating < 0 {
		rating = 0
	}
	if rating > 5 {
		rating = 5
	}

	return models.BookReview{
		Entry: models.Entry{
			Slug:        slug,
			Title:       title,
			Summary:     "",
			BodyHTML:    body,
			TOC:         toc,
			Section:     "books",
			PublishedAt: t,
			ReadTime:    readTime,
			Tags:        nil,
		},
		Author:     author,
		FinishedAt: t,
		Rating:     rating,
	}
}

var mdParser = goldmark.New(
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	goldmark.WithRendererOptions(html.WithUnsafe()),
)

func mdFileToHtml(pathToMd string) (template.HTML, int, []models.TOCItem, error) {
	mdFile, err := os.ReadFile(pathToMd)
	if err != nil {
		return "", 0, nil, err
	}

	var buf bytes.Buffer
	if err := mdParser.Convert(mdFile, &buf); err != nil {
		return "", 0, nil, err
	}

	raw := string(mdFile)
	words := len(strings.Fields(raw))
	readTime := (words + 199) / 200
	if readTime < 1 {
		readTime = 1
	}

	return template.HTML(buf.Bytes()), readTime, extractTOC(raw), nil
}

// extractTOC pulls markdown headings (# through ####) in order.
func extractTOC(md string) []models.TOCItem {
	var items []models.TOCItem
	inCode := false

	for _, line := range strings.Split(md, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inCode = !inCode
			continue
		}
		if inCode || !strings.HasPrefix(trimmed, "#") {
			continue
		}

		level := 0
		for level < len(trimmed) && trimmed[level] == '#' {
			level++
		}
		if level == 0 || level > 4 || level >= len(trimmed) || trimmed[level] != ' ' {
			continue
		}

		title := strings.TrimSpace(trimmed[level:])
		if title == "" {
			continue
		}
		items = append(items, models.TOCItem{
			Level: level,
			Title: title,
			ID:    headingSlug(title),
		})
	}
	return items
}

// headingSlug matches goldmark's AutoHeadingID format.
func headingSlug(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			lastDash = false
		case r == ' ' || r == '-' || r == '_':
			if b.Len() > 0 && !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.TrimRight(b.String(), "-")
}
