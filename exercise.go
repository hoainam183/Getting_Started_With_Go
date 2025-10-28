package main

import (
	"strings"

	"fmt"
)

func WordCount(s string) map[string]int {
	m := make(map[string]int)
	for _, value := range strings.Fields(s) {
		m[value] = m[value] + 1
	}
	return m
}

func main() {
	fmt.Println(WordCount("I am learning Go Go Go"))
}
