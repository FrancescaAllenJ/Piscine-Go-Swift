package piscine

import (
	"sort"
	"strings"
)

func MaxWordCountN(text string, n int) map[string]int {
	// Trim leading and trailing spaces
	text = strings.TrimSpace(text)

	// Collapse multiple spaces into a single space
	text = strings.Join(strings.Fields(text), " ")

	// Split the string into words using Fields (which already handles excess spaces)
	words := strings.Fields(text)

	// Initialize a map to count word occurrences
	wordCount := make(map[string]int)
	for _, word := range words {
		wordCount[word]++
	}

	// Create a slice of words and their counts
	type wordFreq struct {
		word  string
		count int
	}

	var sortedWords []wordFreq
	for word, count := range wordCount {
		sortedWords = append(sortedWords, wordFreq{word, count})
	}

	// Sort by count (descending), then lexicographically by word if counts are equal
	sort.Slice(sortedWords, func(i, j int) bool {
		if sortedWords[i].count == sortedWords[j].count {
			return sortedWords[i].word < sortedWords[j].word
		}
		return sortedWords[i].count > sortedWords[j].count
	})

	// Return the top n words
	result := make(map[string]int)
	for i := 0; i < n && i < len(sortedWords); i++ {
		result[sortedWords[i].word] = sortedWords[i].count
	}

	return result
}
