package crate

import (
	"bufio"
	"io"
	"log"
	"strings"
)

// ReadLines from io.Reader, return a slice of lines
func ReadLines(r io.Reader) []string {
	var buf []string

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		buf = append(buf, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		log.Fatal("reading line from STDIN, err")
	}

	return buf
}

// Compact removes duplicate items.
func Compact[T comparable](slice []T) []T {
	seen := make(map[T]bool, len(slice))
	result := make([]T, 0, len(slice))

	for _, v := range slice {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}

	return result
}

// ShortenString removes all characters from string after and including occurrences of specified char
func ShortenString(input string, character string) string {
	index := strings.Index(input, character) - 1
	if index >= 0 {
		input = input[:index]
	}
	return input
}
