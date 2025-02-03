package piscine

import (
	"sort"
	"strings"
)

func MaxWordCountN(text string, n int) map[string]int {
	wordCounts := make(map[string]int)
	cleanedText := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return r
		}
		return ' '
	}, text)
	words := strings.Fields(cleanedText)
	for _, word := range words {
		word = strings.ToLower(word)
		wordCounts[word]++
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
		result[freqList[i].word] = freqList[i].count
	}
	return result
}
