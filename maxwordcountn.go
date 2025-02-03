package piscine

import (
	"sort"
	"strings"
)

func MaxWordCountN(text string, n int) map[string]int {
	wordCounts := make(map[string]int)
	originalWords := make(map[string]string)

	cleanedText := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return r
		}
		return ' '
	}, text)

	words := strings.Fields(cleanedText)
	for _, word := range words {
		if word == "" {
			continue
		}
		lowerWord := strings.ToLower(word)
		wordCounts[lowerWord]++
		if _, exists := originalWords[lowerWord]; !exists {
			originalWords[lowerWord] = word
		}
	}

	type wordFreq struct {
		word  string
		count int
	}

	var freqList []wordFreq
	for word, count := range wordCounts {
		freqList = append(freqList, wordFreq{word, count})
	}

	sort.Slice(freqList, func(i, j int) bool {
		if freqList[i].count == freqList[j].count {
			return freqList[i].word < freqList[j].word
		}
		return freqList[i].count > freqList[j].count
	})

	result := make(map[string]int)
	for i := 0; i < n && i < len(freqList); i++ {
		result[originalWords[freqList[i].word]] = freqList[i].count
	}

	return result
}
