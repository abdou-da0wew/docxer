package docsearcher

import (
	"math"
	"sort"

	"github.com/neowspack/docxer/core/types"
)

func Search(idx *types.SiteIndex, query string, topN int) []types.SearchResult {
	if topN <= 0 || topN > 50 {
		topN = 10
	}

	queryTokens := Tokenize(query)
	if len(queryTokens) == 0 {
		return nil
	}

	type scored struct {
		id    string
		score float64
	}

	var results []scored

	for _, chunk := range idx.Chunks {
		vector, ok := idx.TFIDF.DocVectors[chunk.ID]
		if !ok {
			continue
		}

		score := cosineSimilarity(queryTokens, vector, &idx.TFIDF, idx.Norms[chunk.ID])
		if score > 0 {
			results = append(results, scored{id: chunk.ID, score: score})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	if len(results) > topN {
		results = results[:topN]
	}

	chunkMap := make(map[string]types.Chunk, len(idx.Chunks))
	for _, c := range idx.Chunks {
		chunkMap[c.ID] = c
	}

	searchResults := make([]types.SearchResult, 0, len(results))
	for _, r := range results {
		chunk, ok := chunkMap[r.id]
		if !ok {
			continue
		}
		searchResults = append(searchResults, types.SearchResult{
			ChunkID: r.id,
			URL:     chunk.URL,
			Title:   chunk.Title,
			Heading: chunk.Heading,
			Content: truncateSummary(chunk.Content, 150),
			Score:   math.Round(r.score*10000) / 10000,
		})
	}

	return searchResults
}

func SearchAll(indexes map[string]*types.SiteIndex, query string, topN int) []types.SearchResult {
	if topN <= 0 || topN > 50 {
		topN = 10
	}

	queryTokens := Tokenize(query)
	if len(queryTokens) == 0 {
		return nil
	}

	type scored struct {
		id     string
		siteID string
		score  float64
	}

	var all []scored

	for siteID, idx := range indexes {
		for _, chunk := range idx.Chunks {
			vector, ok := idx.TFIDF.DocVectors[chunk.ID]
			if !ok {
				continue
			}

			score := cosineSimilarity(queryTokens, vector, &idx.TFIDF, idx.Norms[chunk.ID])
			if score > 0 {
				all = append(all, scored{id: chunk.ID, siteID: siteID, score: score})
			}
		}
	}

	sort.Slice(all, func(i, j int) bool {
		return all[i].score > all[j].score
	})

	if len(all) > topN {
		all = all[:topN]
	}

	chunkMap := make(map[string]types.Chunk)
	for _, idx := range indexes {
		for _, c := range idx.Chunks {
			chunkMap[c.ID] = c
		}
	}

	results := make([]types.SearchResult, 0, len(all))
	for _, r := range all {
		chunk, ok := chunkMap[r.id]
		if !ok {
			continue
		}
		results = append(results, types.SearchResult{
			SiteID:  r.siteID,
			ChunkID: r.id,
			URL:     chunk.URL,
			Title:   chunk.Title,
			Heading: chunk.Heading,
			Content: truncateSummary(chunk.Content, 150),
			Score:   math.Round(r.score*10000) / 10000,
		})
	}

	return results
}

func tokenizeQuery(query string) []string {
	return Tokenize(query)
}

func truncateSummary(s string, maxWords int) string {
	words := splitFields(s)
	if len(words) <= maxWords {
		return s
	}
	return joinFields(words[:maxWords]) + "..."
}

func splitFields(s string) []string {
	var out []string
	var cur []byte
	for i := 0; i < len(s); i++ {
		if s[i] <= ' ' {
			if len(cur) > 0 {
				out = append(out, string(cur))
				cur = cur[:0]
			}
		} else {
			cur = append(cur, s[i])
		}
	}
	if len(cur) > 0 {
		out = append(out, string(cur))
	}
	return out
}

func joinFields(parts []string) string {
	n := 0
	for _, p := range parts {
		n += len(p) + 1
	}
	b := make([]byte, 0, n-1)
	for i, p := range parts {
		if i > 0 {
			b = append(b, ' ')
		}
		b = append(b, p...)
	}
	return string(b)
}

func cosineSimilarity(queryTokens []string, docVector map[string]float64, tfidf *types.TFIDFIndex, precomputedNorm float64) float64 {
	if len(queryTokens) == 0 {
		return 0
	}

	numerator := 0.0
	queryNorm := 0.0

	queryTF := make(map[string]float64, 10)
	for _, t := range queryTokens {
		queryTF[t]++
	}

	qLen := float64(len(queryTokens))

	for _, t := range queryTokens {
		idf, ok := tfidf.IDFCache[t]
		if !ok {
			docFreq := tfidf.DocFreq[t]
			if docFreq > 0 {
				idf = 1.0 + math.Log(float64(tfidf.NumDocs)/float64(docFreq))
			} else {
				idf = 1.0
			}
			tfidf.IDFCache[t] = idf
		}

		tf := queryTF[t]
		qWeight := (0.5 + 0.5*tf/qLen) * idf
		queryNorm += qWeight * qWeight

		if dWeight, exists := docVector[t]; exists {
			numerator += qWeight * dWeight * idf
		}
	}

	if queryNorm == 0 {
		return 0
	}

	denom := math.Sqrt(queryNorm) * precomputedNorm
	if denom == 0 {
		return 0
	}

	return numerator / denom
}
