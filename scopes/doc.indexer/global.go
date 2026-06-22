package docindexer

import (
	"math"
	"sort"
	"sync"

	"github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/scopes/doc.storage"
)

type GlobalIndex struct {
	mu         sync.RWMutex
	Indexes    map[string]*types.SiteIndex
	Vocabulary map[string]int
	DocFreq    map[string]int
	NumDocs    int
	AvgDocLen  float64
	IDFCache   map[string]float64
	AllNorms   map[string]float64

	store *docstorage.Store
}

func NewGlobalIndex(store *docstorage.Store) *GlobalIndex {
	return &GlobalIndex{
		Indexes:    make(map[string]*types.SiteIndex),
		Vocabulary: make(map[string]int),
		DocFreq:    make(map[string]int),
		IDFCache:   make(map[string]float64),
		AllNorms:   make(map[string]float64),
		store:      store,
	}
}

func (g *GlobalIndex) LoadAll() error {
	g.mu.Lock()
	defer g.mu.Unlock()

	sites, err := g.store.ListSites()
	if err != nil {
		return err
	}

	g.Indexes = make(map[string]*types.SiteIndex, len(sites))
	for _, site := range sites {
		idx, err := g.store.LoadIndex(site.ID)
		if err != nil || idx == nil {
			continue
		}
		g.Indexes[site.ID] = idx
	}

	return nil
}

func (g *GlobalIndex) Rebuild() error {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.Vocabulary = make(map[string]int)
	g.DocFreq = make(map[string]int)
	g.NumDocs = 0
	g.AvgDocLen = 0
	g.IDFCache = make(map[string]float64)
	g.AllNorms = make(map[string]float64)

	if len(g.Indexes) == 0 {
		return nil
	}

	vocabIndex := 0
	totalDocs := 0
	totalLen := 0.0

	for _, idx := range g.Indexes {
		for term := range idx.TFIDF.Vocabulary {
			if _, exists := g.Vocabulary[term]; !exists {
				g.Vocabulary[term] = vocabIndex
				vocabIndex++
			}
		}
		for term, df := range idx.TFIDF.DocFreq {
			g.DocFreq[term] += df
		}
		g.NumDocs += idx.TFIDF.NumDocs

		n := idx.TFIDF.NumDocs
		totalDocs += n
		totalLen += idx.TFIDF.AvgDocLength * float64(n)
	}

	if totalDocs > 0 {
		g.AvgDocLen = totalLen / float64(totalDocs)
	}

	for term, df := range g.DocFreq {
		if df > 0 {
			g.IDFCache[term] = 1.0 + math.Log(float64(g.NumDocs)/float64(df))
		}
	}

	for siteID, idx := range g.Indexes {
		for chunkID, vector := range idx.TFIDF.DocVectors {
			norm := 0.0
			for term, w := range vector {
				idf := g.IDFCache[term]
				if idf == 0 {
					idf = 1.0
				}
				norm += w * w * idf * idf
			}
			if norm > 0 {
				g.AllNorms[siteID+"/"+chunkID] = math.Sqrt(norm)
			}
		}
	}

	return nil
}

func (g *GlobalIndex) Search(query types.SearchQuery, topN int) ([]types.SearchResult, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	if topN <= 0 || topN > 50 {
		topN = 10
	}

	queryTokens := Tokenize(query.Text)
	if len(queryTokens) == 0 {
		return nil, nil
	}

	queryTF := make(map[string]float64, 10)
	for _, t := range queryTokens {
		queryTF[t]++
	}
	qLen := float64(len(queryTokens))

	queryNorm := 0.0
	queryWeights := make(map[string]float64, len(queryTF))
	for t, tf := range queryTF {
		idf := g.IDFCache[t]
		if idf == 0 {
			idf = 1.0
		}
		qWeight := (0.5 + 0.5*tf/qLen) * idf
		queryWeights[t] = qWeight
		queryNorm += qWeight * qWeight
	}
	if queryNorm == 0 {
		return nil, nil
	}
	qn := math.Sqrt(queryNorm)

	type scored struct {
		id     string
		siteID string
		score  float64
	}

	var results []scored

	for siteID, idx := range g.Indexes {
		for _, chunk := range idx.Chunks {
			vector, ok := idx.TFIDF.DocVectors[chunk.ID]
			if !ok {
				continue
			}

			norm, ok := g.AllNorms[siteID+"/"+chunk.ID]
			if !ok || norm == 0 {
				continue
			}

			numerator := 0.0
			for t, qWeight := range queryWeights {
				dWeight, exists := vector[t]
				if !exists {
					continue
				}
				idf := g.IDFCache[t]
				if idf == 0 {
					idf = 1.0
				}
				numerator += qWeight * dWeight * idf
			}

			if numerator == 0 {
				continue
			}

			score := numerator / (qn * norm)
			if score > 0 {
				results = append(results, scored{id: chunk.ID, siteID: siteID, score: score})
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	if len(results) > topN {
		results = results[:topN]
	}

	chunkMap := make(map[string]types.Chunk)
	for _, idx := range g.Indexes {
		for _, c := range idx.Chunks {
			chunkMap[c.ID] = c
		}
	}

	searchResults := make([]types.SearchResult, 0, len(results))
	for _, r := range results {
		chunk, ok := chunkMap[r.id]
		if !ok {
			continue
		}
		searchResults = append(searchResults, types.SearchResult{
			SiteID:  r.siteID,
			ChunkID: r.id,
			URL:     chunk.URL,
			Title:   chunk.Title,
			Heading: chunk.Heading,
			Content: truncateWords(chunk.Content, 150),
			Score:   math.Round(r.score*10000) / 10000,
		})
	}

	return searchResults, nil
}

func (g *GlobalIndex) SearchBySite(query types.SearchQuery, siteIDs []string, topN int) ([]types.SearchResult, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	siteSet := make(map[string]bool, len(siteIDs))
	for _, id := range siteIDs {
		siteSet[id] = true
	}

	if topN <= 0 || topN > 50 {
		topN = 10
	}

	queryTokens := Tokenize(query.Text)
	if len(queryTokens) == 0 {
		return nil, nil
	}

	queryTF := make(map[string]float64, 10)
	for _, t := range queryTokens {
		queryTF[t]++
	}
	qLen := float64(len(queryTokens))

	queryNorm := 0.0
	queryWeights := make(map[string]float64, len(queryTF))
	for t, tf := range queryTF {
		idf := g.IDFCache[t]
		if idf == 0 {
			idf = 1.0
		}
		qWeight := (0.5 + 0.5*tf/qLen) * idf
		queryWeights[t] = qWeight
		queryNorm += qWeight * qWeight
	}
	if queryNorm == 0 {
		return nil, nil
	}
	qn := math.Sqrt(queryNorm)

	type scored struct {
		id     string
		siteID string
		score  float64
	}

	var results []scored

	for siteID, idx := range g.Indexes {
		if !siteSet[siteID] {
			continue
		}
		for _, chunk := range idx.Chunks {
			vector, ok := idx.TFIDF.DocVectors[chunk.ID]
			if !ok {
				continue
			}

			norm, ok := g.AllNorms[siteID+"/"+chunk.ID]
			if !ok || norm == 0 {
				continue
			}

			numerator := 0.0
			for t, qWeight := range queryWeights {
				dWeight, exists := vector[t]
				if !exists {
					continue
				}
				idf := g.IDFCache[t]
				if idf == 0 {
					idf = 1.0
				}
				numerator += qWeight * dWeight * idf
			}

			if numerator == 0 {
				continue
			}

			score := numerator / (qn * norm)
			if score > 0 {
				results = append(results, scored{id: chunk.ID, siteID: siteID, score: score})
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	if len(results) > topN {
		results = results[:topN]
	}

	chunkMap := make(map[string]types.Chunk)
	for siteID, idx := range g.Indexes {
		if !siteSet[siteID] {
			continue
		}
		for _, c := range idx.Chunks {
			chunkMap[c.ID] = c
		}
	}

	searchResults := make([]types.SearchResult, 0, len(results))
	for _, r := range results {
		chunk, ok := chunkMap[r.id]
		if !ok {
			continue
		}
		searchResults = append(searchResults, types.SearchResult{
			SiteID:  r.siteID,
			ChunkID: r.id,
			URL:     chunk.URL,
			Title:   chunk.Title,
			Heading: chunk.Heading,
			Content: truncateWords(chunk.Content, 150),
			Score:   math.Round(r.score*10000) / 10000,
		})
	}

	return searchResults, nil
}

func (g *GlobalIndex) GetStats() types.GlobalIndexStats {
	g.mu.RLock()
	defer g.mu.RUnlock()

	breakdown := make(map[string]int, len(g.Indexes))
	totalChunks := 0
	totalPages := 0
	totalWords := 0

	for siteID, idx := range g.Indexes {
		breakdown[siteID] = idx.TotalChunks
		totalChunks += idx.TotalChunks
		totalPages += idx.Pages
		totalWords += idx.TotalWords
	}

	return types.GlobalIndexStats{
		TotalSites:     len(g.Indexes),
		TotalChunks:    totalChunks,
		TotalPages:     totalPages,
		TotalWords:     totalWords,
		VocabularySize: len(g.Vocabulary),
		SiteBreakdown:  breakdown,
	}
}

func (g *GlobalIndex) Refresh() error {
	if err := g.LoadAll(); err != nil {
		return err
	}
	return g.Rebuild()
}

func truncateWords(s string, maxWords int) string {
	var fields []string
	var cur []byte
	for i := 0; i < len(s); i++ {
		if s[i] <= ' ' {
			if len(cur) > 0 {
				fields = append(fields, string(cur))
				cur = cur[:0]
			}
		} else {
			cur = append(cur, s[i])
		}
	}
	if len(cur) > 0 {
		fields = append(fields, string(cur))
	}

	if len(fields) <= maxWords {
		return s
	}

	n := 0
	for i := 0; i < maxWords; i++ {
		n += len(fields[i]) + 1
	}
	b := make([]byte, 0, n-1)
	for i := 0; i < maxWords; i++ {
		if i > 0 {
			b = append(b, ' ')
		}
		b = append(b, fields[i]...)
	}
	return string(b) + "..."
}
