package piscine

import (
	"fmt"
	"sort"
	"strings"
)

func MaxWordCountN(text string, n int) map[string]int {
	words := strings.Fields(text)

	// Debugging: print words to see if any empty strings are being added
	fmt.Println("Words after splitting:", words)

	wordCount := make(map[string]int)
	for _, word := range words {
		wordCount[word]++
	}

	type wordFreq struct {
		word  string
		count int
	}

	var sortedWords []wordFreq
	for word, count := range wordCount {
		sortedWords = append(sortedWords, wordFreq{word, count})
	}

	sort.Slice(sortedWords, func(i, j int) bool {
		if sortedWords[i].count == sortedWords[j].count {
			return sortedWords[i].word < sortedWords[j].word
		}
		return sortedWords[i].count > sortedWords[j].count
	})

	result := make(map[string]int)
	for i := 0; i < n && i < len(sortedWords); i++ {
		result[sortedWords[i].word] = sortedWords[i].count
	}

	return result
}
