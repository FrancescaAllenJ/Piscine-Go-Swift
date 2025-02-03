package piscine

import (
	"sort"
	"strings"
)

func MaxWordCountN(text string, n int) map[string]int {
	wordCounts := make(map[string]int)
	originalWords := make(map[string]string)

	// Clean the input by removing non-alphabet characters and replacing them with spaces
	cleanedText := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return r
		}
		return ' ' // replace non-alphabet characters with space
	}, text)

	// Split cleaned text into words
	words := strings.Fields(cleanedText) // Fields will ignore multiple spaces and empty strings
	for _, word := range words {
		if word == "" { // Skip any empty word (even though Fields should handle it)
			continue
		}
		lowerWord := strings.ToLower(word) // Count case-insensitively
		wordCounts[lowerWord]++
		// Store the first occurrence of the word (case-sensitive)
		if _, exists := originalWords[lowerWord]; !exists {
			originalWords[lowerWord] = word
		}
	}

	// Prepare a list to sort
	type wordFreq struct {
		word  string
		count int
	}

	var freqList []wordFreq
	for word, count := range wordCounts {
		freqList = append(freqList, wordFreq{word, count})
	}

	// Sort the frequency list first by count (descending), then by word (ascending)
	sort.Slice(freqList, func(i, j int) bool {
		if freqList[i].count == freqList[j].count {
			return freqList[i].word < freqList[j].word // Sort alphabetically for tie-breaking
		}
		return freqList[i].count > freqList[j].count // Sort by count in descending order
	})

	// Prepare the final result map
	result := make(map[string]int)
	for i := 0; i < n && i < len(freqList); i++ {
		result[originalWords[freqList[i].word]] = freqList[i].count
	}

	return result
}
