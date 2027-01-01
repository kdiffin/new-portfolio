package content

import (
	"bytes"
	"html/template"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"new-portfolio/internal/models"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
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
	goldmark.WithParserOptions(
		parser.WithAutoHeadingID(),
		parser.WithASTTransformers(util.Prioritized(&figureTransformer{}, 100)),
	),
	goldmark.WithRendererOptions(
		html.WithUnsafe(),
		renderer.WithNodeRenderers(util.Prioritized(&figureHTMLRenderer{}, 100)),
	),
)

var (
	kindFigure     = ast.NewNodeKind("Figure")
	kindFigcaption = ast.NewNodeKind("Figcaption")
)

type figureNode struct {
	ast.BaseBlock
}

func (n *figureNode) Kind() ast.NodeKind { return kindFigure }

func (n *figureNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

type figcaptionNode struct {
	ast.BaseBlock
}

func (n *figcaptionNode) Kind() ast.NodeKind { return kindFigcaption }

func (n *figcaptionNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

type figureHTMLRenderer struct{}

func (r *figureHTMLRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindFigure, r.renderFigure)
	reg.Register(kindFigcaption, r.renderFigcaption)
}

func (r *figureHTMLRenderer) renderFigure(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString("<figure>\n")
	} else {
		_, _ = w.WriteString("</figure>\n")
	}
	return ast.WalkContinue, nil
}

func (r *figureHTMLRenderer) renderFigcaption(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString("<figcaption>")
	} else {
		_, _ = w.WriteString("</figcaption>\n")
	}
	return ast.WalkContinue, nil
}

// figureTransformer adds intrinsic width/height attributes to local /static/
// images (preventing CLS) and wraps a standalone image paragraph followed by
// a single-emphasis paragraph (*Caption with [links](...)*) into
// <figure><img ...><figcaption>...</figcaption></figure>.
type figureTransformer struct{}

func (t *figureTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	var imgParas []*ast.Paragraph

	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := n.(type) {
		case *ast.Image:
			setImageDimensions(v)
		case *ast.Paragraph:
			if v.ChildCount() == 1 {
				if _, ok := v.FirstChild().(*ast.Image); ok {
					imgParas = append(imgParas, v)
				}
			}
		}
		return ast.WalkContinue, nil
	})

	for _, p := range imgParas {
		parent := p.Parent()
		if parent == nil {
			continue
		}
		capPara, em := nextCaptionParagraph(p)
		if capPara == nil {
			continue
		}

		img := p.FirstChild().(*ast.Image)
		fig := &figureNode{}
		caption := &figcaptionNode{}
		for c := em.FirstChild(); c != nil; {
			next := c.NextSibling()
			caption.AppendChild(caption, c)
			c = next
		}
		fig.AppendChild(fig, img)
		fig.AppendChild(fig, caption)
		parent.ReplaceChild(parent, p, fig)
		parent.RemoveChild(parent, capPara)
	}
}

func nextCaptionParagraph(p *ast.Paragraph) (*ast.Paragraph, *ast.Emphasis) {
	next, ok := p.NextSibling().(*ast.Paragraph)
	if !ok || next.ChildCount() != 1 {
		return nil, nil
	}
	em, ok := next.FirstChild().(*ast.Emphasis)
	if !ok || em.Level != 1 {
		return nil, nil
	}
	return next, em
}

func setImageDimensions(img *ast.Image) {
	if _, ok := img.AttributeString("width"); ok {
		return
	}
	if _, ok := img.AttributeString("height"); ok {
		return
	}

	src := string(img.Destination)
	if !strings.HasPrefix(src, "/static/") {
		return
	}

	baseDir, err := filepath.Abs("./ui/static")
	if err != nil {
		return
	}
	fullPath := filepath.Clean(filepath.Join(baseDir, filepath.FromSlash(strings.TrimPrefix(src, "/static/"))))
	if fullPath != baseDir && !strings.HasPrefix(fullPath, baseDir+string(filepath.Separator)) {
		return
	}

	f, err := os.Open(fullPath)
	if err != nil {
		return
	}
	defer f.Close()

	cfg, _, err := image.DecodeConfig(f)
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return
	}

	img.SetAttributeString("width", []byte(strconv.Itoa(cfg.Width)))
	img.SetAttributeString("height", []byte(strconv.Itoa(cfg.Height)))
}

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
