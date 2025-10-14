package lesson1

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func Task1() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("no arguments")
		return
	}

	if len(args) > 1 {
		fmt.Println("too many arguments")
		return
	}

	filename := args[0]
	content, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println(err)
	}

	words := strings.Split(string(content), " ")
	counter := make(map[string]int64)
	var uniqueWords []string
	for _, word := range words {
		if exists := counter[word]; exists > 0 {
			counter[word] += 1
			continue
		}
		counter[word] = 1
		uniqueWords = append(uniqueWords, word)
	}

	slices.SortFunc(uniqueWords, func(a, b string) int {
		if counter[a] > counter[b] {
			return -1
		}
		if counter[a] < counter[b] {
			return 1
		}
		return 0
	})

	amount := len(uniqueWords)
	if amount > 10 {
		amount = 10
	}
	for _, word := range uniqueWords[:amount] {
		fmt.Println(word, counter[word])
	}
}
