package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/pkg/registry"
)

func main() {
	docsDir := "docs"
	outputDir := ".doc/data/docxer-docs"
	siteName := "Docxer Documentation"
	siteID := "docxer-docs"

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Fatalf("Create output dir: %v", err)
	}

	entries, err := os.ReadDir(docsDir)
	if err != nil {
		log.Fatalf("Read docs dir: %v", err)
	}

	var chunks []types.Chunk
	pageMeta := make(map[string]types.PageMeta)
	chunkIndex := 0

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		baseName := strings.TrimSuffix(entry.Name(), ".md")
		path := filepath.Join(docsDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			log.Printf("Skip %s: %v", entry.Name(), err)
			continue
		}

		content := string(data)
		title := entryToTitle(entry.Name())
		url := "https://docxer.dev/docs/" + baseName

		pageWordCount := countWords(content)

	paragraphs := splitByHeadings(content)

		pageChunks := 0
		for _, para := range paragraphs {
			if len(strings.TrimSpace(para.content)) < 20 {
				continue
			}
			heading := para.heading
			if heading == "" {
				heading = "# " + title
			}
			chunkID := fmt.Sprintf("docxer-%s-%d", baseName, chunkIndex)
			chunks = append(chunks, types.Chunk{
				ID:      chunkID,
				SiteID:  siteID,
				URL:     url,
				Title:   title,
				Heading: heading,
				Content: para.content,
				Tokens:  countTokens(para.content),
			})
			chunkIndex++
			pageChunks++
		}

		pageMeta[url] = types.PageMeta{
			URL:       url,
			Title:     title,
			WordCount: pageWordCount,
		}
		log.Printf("  %s: %d chunks", entry.Name(), pageChunks)
	}

	tfidf := registry.BuildTFIDF(chunks)
	norms := registry.PrecomputeNorms(tfidf)
	idfCache := registry.PrecomputeIDFCache(tfidf)
	tfidf.IDFCache = idfCache

	totalWords := 0
	for _, c := range chunks {
		totalWords += countWords(c.Content)
	}

	var categories []string
	catSet := make(map[string]bool)
	for _, c := range chunks {
		if c.Category != "" && !catSet[c.Category] {
			categories = append(categories, c.Category)
			catSet[c.Category] = true
		}
	}

	idx := &types.SiteIndex{
		Version:      "1",
		SiteID:       siteID,
		CrawledAt:    time.Now().UTC(),
		Pages:        len(pageMeta),
		TotalChunks:  len(chunks),
		TotalWords:   totalWords,
		Categories:   categories,
		Chunks:       chunks,
		TFIDF:        *tfidf,
		PageMetadata: pageMeta,
		Norms:        norms,
	}

	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		log.Fatalf("Marshal index: %v", err)
	}

	outputPath := filepath.Join(outputDir, "index.json")
	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		log.Fatalf("Write index: %v", err)
	}

	log.Printf("Index written to %s", outputPath)
	log.Printf("Stats: %d pages, %d chunks, %d words", idx.Pages, idx.TotalChunks, idx.TotalWords)
	log.Printf("TF-IDF vocabulary: %d terms", len(tfidf.Vocabulary))

	updateSitesJSON(siteID, siteName, idx.Pages, idx.TotalChunks)
}

func entryToTitle(name string) string {
	s := strings.TrimSuffix(name, ".md")
	s = strings.ReplaceAll(s, "-", " ")
	s = strings.ReplaceAll(s, "_", " ")
	if len(s) > 0 {
		runes := []rune(s)
		runes[0] = unicode.ToUpper(runes[0])
		s = string(runes)
	}
	return s
}

type paragraph struct {
	heading string
	content string
}

func splitByHeadings(md string) []paragraph {
	lines := strings.Split(md, "\n")
	var paragraphs []paragraph
	var currentHeading string
	var currentContent strings.Builder

	flush := func() {
		content := strings.TrimSpace(currentContent.String())
		if content != "" {
			paragraphs = append(paragraphs, paragraph{
				heading: currentHeading,
				content: content,
			})
		}
		currentContent.Reset()
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") {
			flush()
			currentHeading = trimmed
			continue
		}
		currentContent.WriteString(line)
		currentContent.WriteString("\n")
	}
	flush()

	return paragraphs
}

func countWords(s string) int {
	count := 0
	inWord := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if !inWord {
				count++
				inWord = true
			}
		} else {
			inWord = false
		}
	}
	return count
}

func countTokens(s string) int {
	return countWords(s)
}

func updateSitesJSON(siteID, siteName string, pages, chunks int) {
	sitesPath := ".doc/data/sites.json"

	var scf types.SiteConfigFile
	if data, err := os.ReadFile(sitesPath); err == nil {
		json.Unmarshal(data, &scf)
	}

	found := false
	for i, s := range scf.Sites {
		if s.ID == siteID {
			scf.Sites[i].PageCount = pages
			scf.Sites[i].ChunkCount = chunks
			scf.Sites[i].LastIndexedAt = time.Now().UTC().Format(time.RFC3339)
			found = true
			break
		}
	}

	if !found {
		scf.Sites = append(scf.Sites, types.SiteConfig{
			ID:            siteID,
			Name:          siteName,
			BaseURL:       "https://docxer.dev/docs",
			DiscoverMethod: "html",
			Concurrency:   1,
			RequestDelayMs: 0,
			PageCount:     pages,
			ChunkCount:    chunks,
			CreatedAt:     time.Now().UTC().Format(time.RFC3339),
			LastIndexedAt: time.Now().UTC().Format(time.RFC3339),
		})
	}

	data, _ := json.MarshalIndent(scf, "", "  ")
	os.WriteFile(sitesPath, data, 0644)
	log.Printf("Updated sites.json with %s (%d pages, %d chunks)", siteID, pages, chunks)
}
