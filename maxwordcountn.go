package piscine

import (
	"sort"
	"strings"
)

func MaxWordCountN(text string, n int) map[string]int {
	wordCounts := make(map[string]int)
	words := strings.Fields(text) // Ensures no empty strings are counted

	// Count occurrences of each word
	for _, word := range words {
		wordCounts[word]++
	}

	// Create a slice of word-count pairs
	type wordFreq struct {
		word  string
		count int
	}

	var freqList []wordFreq
	for word, count := range wordCounts {
		freqList = append(freqList, wordFreq{word, count})
	}

	// Sort words by count in descending order, then by ASCII value
	sort.Slice(freqList, func(i, j int) bool {
		if freqList[i].count == freqList[j].count {
			return freqList[i].word < freqList[j].word // Sort alphabetically when counts match
		}
		return freqList[i].count > freqList[j].count
	})

	// Prepare the result map
	result := make(map[string]int)
	for i := 0; i < n && i < len(freqList); i++ {
		result[freqList[i].word] = freqList[i].count
	}

	return result
}
