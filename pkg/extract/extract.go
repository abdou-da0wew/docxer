package extract

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type Page struct {
	Title       string
	Description string
	Content     string
	Headings    []Heading
	Category    string
	Subcategory string
	Links       []string
	CodeBlocks  []string
}

type Heading struct {
	Level   int
	Text    string
	Content string
}

func FromHTML(html string, url string) Page {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return Page{}
	}

	var p Page

	p.Title = strings.TrimSpace(doc.Find("title").First().Text())

	if desc, exists := doc.Find("meta[name='description']").First().Attr("content"); exists {
		p.Description = strings.TrimSpace(desc)
	}

	p.Category, p.Subcategory = inferCategory(url)

	p.Headings = extractHeadings(doc)

	doc.Find("script, style, nav, footer, header, aside").Remove()
	doc.Find(".sidebar, .nav, .menu, .pagination, [role=navigation]").Remove()

	p.Content = extractContent(doc)

	doc.Find("pre code, code").Each(func(i int, s *goquery.Selection) {
		p.CodeBlocks = append(p.CodeBlocks, strings.TrimSpace(s.Text()))
	})

	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		if href, exists := s.Attr("href"); exists {
			if strings.HasPrefix(href, "http") || strings.HasPrefix(href, "/") {
				p.Links = append(p.Links, href)
			}
		}
	})

	return p
}

func extractHeadings(doc *goquery.Document) []Heading {
	var headings []Heading
	current := Heading{}

	doc.Find("h1, h2, h3, h4, h5, h6, p, pre, li, td, th, dt, dd").Each(func(i int, s *goquery.Selection) {
		tag := s.Get(0).Data
		text := strings.TrimSpace(s.Text())
		if text == "" {
			return
		}

		switch tag {
		case "h1", "h2", "h3", "h4", "h5", "h6":
			if current.Text != "" && strings.TrimSpace(current.Content) != "" {
				headings = append(headings, current)
			}
			current = Heading{Level: int(tag[1] - '0'), Text: text}
		default:
			if current.Text == "" {
				current = Heading{Level: 0, Text: "Overview"}
			}
			switch tag {
			case "pre":
				current.Content += "\n```\n" + text + "\n```\n"
			case "li":
				current.Content += "\n- " + text
			case "td", "th":
				current.Content += "| " + text + " "
			default:
				current.Content += text + " "
			}
		}
	})

	if current.Text != "" && strings.TrimSpace(current.Content) != "" {
		headings = append(headings, current)
	}

	return headings
}

func extractContent(doc *goquery.Document) string {
	var parts []string
	doc.Find("h1, h2, h3, h4, h5, h6, p, li, pre, td, th").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())
		if text != "" {
			parts = append(parts, text)
		}
	})
	return strings.Join(parts, "\n\n")
}

func ChunkByHeadings(p Page, url string) []Chunk {
	var chunks []Chunk

	if len(p.Headings) == 0 {
		chunks = append(chunks, Chunk{
			ID:      sanitize(url + "#overview"),
			URL:     url,
			Title:   p.Title,
			Heading: "Overview",
			Content: p.Content,
		})
		return chunks
	}

	for _, h := range p.Headings {
		content := strings.TrimSpace(h.Content)
		if content == "" {
			continue
		}
		chunks = append(chunks, Chunk{
			ID:      sanitize(url + "#" + h.Text),
			URL:     url,
			Title:   p.Title,
			Heading: h.Text,
			Content: content,
		})
	}

	return chunks
}

type Chunk struct {
	ID      string
	URL     string
	Title   string
	Heading string
	Content string
}

func inferCategory(url string) (string, string) {
	url = strings.TrimPrefix(url, "https://")
	url = strings.TrimPrefix(url, "http://")
	parts := strings.Split(strings.Trim(url, "/"), "/")

	for i, p := range parts {
		switch p {
		case "guides", "guide", "docs", "documentation":
			if i+1 < len(parts) {
				return p, parts[i+1]
			}
			return p, ""
		case "reference", "ref":
			if i+1 < len(parts) {
				return p, parts[i+1]
			}
			return p, ""
		case "how-to", "tutorial", "tutorials":
			return "how-to", ""
		case "api", "rest-api":
			return "api", ""
		}
	}

	return "general", ""
}

func sanitize(s string) string {
	s = strings.ReplaceAll(s, "https://", "")
	s = strings.ReplaceAll(s, "http://", "")
	s = strings.ReplaceAll(s, "/", "_")
	s = strings.ReplaceAll(s, "#", "_")
	s = strings.ReplaceAll(s, " ", "_")
	s = strings.ReplaceAll(s, ".", "_")
	s = strings.ReplaceAll(s, "-", "_")
	s = strings.ToLower(s)
	return s
}
