package piscine

import (
	"sort"
	"strings"
)

func MaxWordCountN(text string, n int) map[string]int {
	wordCounts := make(map[string]int)
	words := strings.Fields(text) // Fields automatically removes empty strings

	for _, word := range words {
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
			return freqList[i].word < freqList[j].word // Prioritize lower ASCII value in ties
		}
		return freqList[i].count > freqList[j].count
	})

