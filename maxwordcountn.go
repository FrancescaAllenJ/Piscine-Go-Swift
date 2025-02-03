package piscine

import (
	"sort"
	"strings"
)

func MaxWordCountN(text string, n int) map[string]int {
	// Trim the leading and trailing spaces from the text
	text = strings.TrimSpace(text)

	// Split the text into words, handling multiple spaces correctly
	words := strings.Fields(text)

	// Initialize a map to count word occurrences
	wordCount := make(map[string]int)
	for _, word := range words {
		wordCount[word]++
	}

	// Create a slice to store the words with their counts
	type wordFreq struct {
		word  string
		count int
	}

	var sortedWords []wordFreq
	for word, count := range wordCount {
		sortedWords = append(sortedWords, wordFreq{word, count})
	}

	// Sort words by count (descending), and lexicographically if counts are equal
	sort.Slice(sortedWords, func(i, j int) bool {
		if sortedWords[i].count == sortedWords[j].count {
			return sortedWords[i].word < sortedWords[j].word
		}
		return sortedWords[i].count > sortedWords[j].count
	})

	// Prepare the result map with the top n most frequent words
	result := make(map[string]int)
	for i := 0; i < n && i < len(sortedWords); i++ {
		result[sortedWords[i].word] = sortedWords[i].count
	}

	return result
}
