package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

func sortString(s string) string {
	runes := []rune(s)

	sort.Slice(runes, func(i, j int) bool {
		return runes[i] < runes[j]
	})

	return string(runes)
}

func findAnnagram(sliceString []string) map[string][]string {
	resMap := make(map[string][]string)
	seem := make(map[string]string)

	for _, word := range sliceString {
		lowWord := strings.ToLower(word)
		sortWord := sortString(lowWord)

		if firstWord, exist := seem[sortWord]; exist == true {
			resMap[firstWord] = append(resMap[firstWord], lowWord)
		} else {
			seem[sortWord] = lowWord
			resMap[lowWord] = []string{lowWord}
		}
	}
	for key, value := range resMap {

		if len(value) < 2 {
			delete(resMap, key)
		}else {
			slices.Sort(value)
			resMap[key] = value
		}
}	
return  resMap
}

func main() {
	fmt.Println(findAnnagram([]string{"пятак", "пятка", "тяпка", "листок", "слиток", "столик", "стол"}))
}
