package docsearcher

import (
	"strings"
	"unicode"
)

var searcherStopWords = map[string]bool{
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

func IsStopWord(w string) bool {
	return searcherStopWords[w]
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
				if len(word) >= 2 && len(word) <= 40 && !searcherStopWords[word] {
					words = append(words, word)
				}
			}
		}
	}

	if current.Len() > 0 {
		word := current.String()
		if len(word) >= 2 && len(word) <= 40 && !searcherStopWords[word] {
			words = append(words, word)
		}
	}

	return words
}
