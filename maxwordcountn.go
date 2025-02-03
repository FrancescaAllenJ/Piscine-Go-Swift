package piscine

import (
	"sort"
	"strings"
)

func MaxWordCountN(text string, n int) map[string]int {
	// Split the input text into words
	words := strings.Fields(text)

	// Create a map to count occurrences of each word
	wordCount := make(map[string]int)
	for _, word := range words {
		wordCount[word]++
	}

	// Create a slice to sort the words based on their frequency and ASCII value
	type wordFreq struct {
		word  string
		count int
	}

	var sortedWords []wordFreq
	for word, count := range wordCount {
		sortedWords = append(sortedWords, wordFreq{word, count})
	}

	// Sort the slice by count (descending), then by word (ascending) for ties
	sort.Slice(sortedWords, func(i, j int) bool {
		if sortedWords[i].count == sortedWords[j].count {
			return sortedWords[i].word < sortedWords[j].word
		}
		return sortedWords[i].count > sortedWords[j].count
	})

	// Prepare the result map for the top n words
	result := make(map[string]int)
	for i := 0; i < n && i < len(sortedWords); i++ {
		result[sortedWords[i].word] = sortedWords[i].count
	}

	return result
}
