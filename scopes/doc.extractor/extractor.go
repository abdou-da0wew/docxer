package docextractor

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/neowspack/docxer/core/types"
)

func FromHTML(rawHTML string, pageURL string, maxChunkSize int) ([]*types.Chunk, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(rawHTML))
	if err != nil {
		return nil, err
	}
	return ChunkByHeadings(doc, pageURL, maxChunkSize), nil
}

func extractTitle(doc *goquery.Document) string {
	return strings.TrimSpace(doc.Find("title").First().Text())
}

func extractHeadings(doc *goquery.Document) []types.Heading {
	var headings []types.Heading
	current := types.Heading{}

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
			current = types.Heading{Level: int(tag[1] - '0'), Text: text}
		default:
			if current.Text == "" {
				current = types.Heading{Level: 0, Text: "Overview"}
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

func ChunkByHeadings(doc *goquery.Document, baseURL string, maxChunkSize int) []*types.Chunk {
	title := extractTitle(doc)
	headings := extractHeadings(doc)

	doc.Find("script, style, nav, footer, header, aside").Remove()
	doc.Find(".sidebar, .nav, .menu, .pagination, [role=navigation]").Remove()

	if len(headings) == 0 {
		content := extractContent(doc)
		return []*types.Chunk{{
			ID:      sanitize(baseURL + "#overview"),
			URL:     baseURL,
			Title:   title,
			Heading: "Overview",
			Content: content,
		}}
	}

	var chunks []*types.Chunk
	for _, h := range headings {
		content := strings.TrimSpace(h.Content)
		if content == "" {
			continue
		}
		chunks = append(chunks, &types.Chunk{
			ID:      sanitize(baseURL + "#" + h.Text),
			URL:     baseURL,
			Title:   title,
			Heading: h.Text,
			Content: content,
		})
	}

	return chunks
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
