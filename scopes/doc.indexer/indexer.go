package docindexer

import (
	"math"
	"strings"
	"unicode"

	"github.com/neowspack/docxer/core/types"
)

func BuildTFIDF(chunks []types.Chunk) *types.TFIDFIndex {
	tfidf := &types.TFIDFIndex{
		Vocabulary: make(map[string]int),
		DocFreq:    make(map[string]int),
		DocVectors: make(map[string]map[string]float64),
		NumDocs:    len(chunks),
		IDFCache:   make(map[string]float64),
	}

	totalDocLen := 0
	for _, c := range chunks {
		words := Tokenize(c.Content)
		totalDocLen += len(words)

		tf := make(map[string]float64)
		seen := make(map[string]bool)

		for _, w := range words {
			tf[w]++
			if !seen[w] {
				tfidf.DocFreq[w]++
				seen[w] = true
			}
		}

		maxFreq := 0.0
		for _, f := range tf {
			if f > maxFreq {
				maxFreq = f
			}
		}

		vector := make(map[string]float64, len(tf))
		for w, f := range tf {
			if maxFreq > 0 {
				vector[w] = 0.5 + 0.5*(f/maxFreq)
			}
			if _, ok := tfidf.Vocabulary[w]; !ok {
				tfidf.Vocabulary[w] = len(tfidf.Vocabulary)
			}
		}
		tfidf.DocVectors[c.ID] = vector
	}

	if len(chunks) > 0 {
		tfidf.AvgDocLength = float64(totalDocLen) / float64(len(chunks))
	}

	tfidf.IDFCache = PrecomputeIDFCache(tfidf)

	return tfidf
}

func PrecomputeIDFCache(tfidf *types.TFIDFIndex) map[string]float64 {
	cache := make(map[string]float64, len(tfidf.DocFreq))
	for term, docFreq := range tfidf.DocFreq {
		if docFreq > 0 {
			cache[term] = 1.0 + math.Log(float64(tfidf.NumDocs)/float64(docFreq))
		}
	}
	return cache
}

func PrecomputeNorms(tfidf *types.TFIDFIndex) map[string]float64 {
	norms := make(map[string]float64, len(tfidf.DocVectors))
	for id, vector := range tfidf.DocVectors {
		norm := 0.0
		for term, w := range vector {
			docFreq := tfidf.DocFreq[term]
			idf := 1.0
			if docFreq > 0 {
				idf = 1.0 + math.Log(float64(tfidf.NumDocs)/float64(docFreq))
			}
			norm += w * w * idf * idf
		}
		if norm > 0 {
			norms[id] = math.Sqrt(norm)
		}
	}
	return norms
}

var StopWords = map[string]bool{
	"the": true, "a": true, "an": true, "is": true, "are": true,
	"was": true, "were": true, "be": true, "been": true, "being": true,
	"have": true, "has": true, "had": true, "do": true, "does": true,
	"did": true, "will": true, "would": true, "could": true, "should": true,
	"may": true, "might": true, "shall": true, "can": true, "need": true,
	"to": true, "of": true, "in": true, "for": true, "on": true,
	"with": true, "at": true, "by": true, "from": true, "as": true,
	"into": true, "through": true, "during": true, "before": true,
	"after": true, "above": true, "below": true, "between": true,
	"out": true, "off": true, "over": true, "under": true, "again": true,
	"further": true, "then": true, "once": true, "here": true, "there": true,
	"when": true, "where": true, "why": true, "how": true, "all": true,
	"each": true, "every": true, "both": true, "few": true, "more": true,
	"most": true, "other": true, "some": true, "such": true, "no": true,
	"nor": true, "not": true, "only": true, "own": true, "same": true,
	"so": true, "than": true, "too": true, "very": true, "just": true,
	"because": true, "but": true, "and": true, "or": true, "if": true,
	"while": true, "although": true, "this": true, "that": true, "these": true,
	"those": true, "i": true, "me": true, "my": true, "myself": true,
	"we": true, "our": true, "ours": true, "you": true, "your": true,
	"yours": true, "he": true, "him": true, "his": true, "she": true,
	"her": true, "hers": true, "it": true, "its": true, "they": true,
	"them": true, "their": true, "theirs": true, "what": true, "which": true,
	"who": true, "whom": true, "whose": true, "about": true, "up": true,
	"dont": true, "doesnt": true, "didnt": true, "wont": true,
	"wouldnt": true, "shouldnt": true, "couldnt": true, "cant": true,
	"isnt": true, "arent": true, "wasnt": true, "werent": true, "hasnt": true,
	"havent": true, "hadnt": true, "lets": true, "thats": true, "theres": true,
	"heres": true, "page": true, "pages": true, "content": true, "section": true,
	"also": true, "via": true, "using": true, "used": true, "use": true,
	"get": true, "got": true, "see": true, "seealso": true, "note": true,
	"info": true, "warning": true, "tip": true, "caution": true, "important": true,
}

func Tokenize(text string) []string {
	text = strings.ToLower(text)

	var words []string
	var current strings.Builder
	current.Grow(20)

	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			current.WriteRune(r)
		} else {
			if current.Len() > 0 {
				word := current.String()
				current.Reset()
				if len(word) >= 2 && len(word) <= 40 && !StopWords[word] {
					words = append(words, word)
				}
			}
		}
	}

	if current.Len() > 0 {
		word := current.String()
		if len(word) >= 2 && len(word) <= 40 && !StopWords[word] {
			words = append(words, word)
		}
	}

	return words
}
