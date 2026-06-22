package docindexer

import (
	"math"
	"strings"

	"github.com/neowspack/docxer/core/types"
)

func ScoreChunk(chunk *types.Chunk) float64 {
	score := 0.0

	contentLen := len(chunk.Content)
	if contentLen >= 100 && contentLen <= 3000 {
		score += 0.3
	} else if contentLen >= 50 && contentLen <= 5000 {
		score += 0.15
	}

	if chunk.Heading != "" {
		score += 0.25
	}

	if chunk.Summary != "" {
		score += 0.25
	}

	cleanRatio := float64(len(strings.Fields(chunk.Content))) / float64(max(contentLen, 1))
	if cleanRatio > 0.3 {
		score += 0.2
	}

	return math.Min(score, 1.0)
}

func IsIrrelevant(chunk *types.Chunk) bool {
	contentLen := len(chunk.Content)
	if contentLen < 20 {
		return true
	}
	if contentLen > 10000 {
		return true
	}

	if len(strings.Fields(chunk.Content)) < 5 {
		return true
	}

	navWords := []string{
		"navigation", "sidebar", "footer", "menu",
		"breadcrumb", "toc", "table of contents",
		"cookie", "consent", "copyright",
	}

	headingLower := strings.ToLower(chunk.Heading)
	for _, w := range navWords {
		if strings.Contains(headingLower, w) {
			return true
		}
	}

	return false
}
