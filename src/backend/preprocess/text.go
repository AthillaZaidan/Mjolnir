package preprocess

import (
	"os"
	"strings"
	"unicode"

	"github.com/kljensen/snowball"
)

func LoadText(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Tokenizer + Normalizer	: lowercase, remove symbols, split by whitespace
func NormalTokenizer(text string) []string {
	text = strings.ToLower(text)
	cleaned := strings.Map(func(char rune) rune {
		if unicode.IsLetter(char) || unicode.IsSpace(char) {
			return char
		}
		return -1
	}, text)

	return strings.Fields(cleaned)
}

// Remove Stopwords from list of tokens
func RemoveStopWords(tokens []string) []string {
	filtered := []string{}
	for _, token := range tokens {
		if _, found := stopWords[token]; !found {
			filtered = append(filtered, token)
		}
	}
	return filtered
}

// Stemmer
func Stemmer(tokens []string) []string {
	for i, token := range tokens {
		stemmed, err := snowball.Stem(token, "english", true)
		if err == nil {
			tokens[i] = stemmed
		}
	}

	return tokens
}


