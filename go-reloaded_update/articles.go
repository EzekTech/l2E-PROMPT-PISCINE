package main

import (
	"regexp"
	"strings"
)

// isVowelOrH returns true if the word starts with a vowel or 'h' (case-insensitive).
func isVowelOrH(word string) bool {
	if word == "" {
		return false
	}
	switch strings.ToLower(string(word[0])) {
	case "a", "e", "i", "o", "u", "h":
		return true
	}
	return false
}

// FixArticles replaces 'a' with 'an' when the next word starts with a vowel or 'h'.
func FixArticles(text string) string {
	re := regexp.MustCompile(`(?i)\b(a)\b(\s+)([aeiouhAEIOUH]\w*)`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		parts := re.FindStringSubmatch(match)
		if len(parts) < 4 {
			return match
		}
		article := parts[1]
		space := parts[2]
		nextWord := parts[3]

		if article == "A" {
			return "An" + space + nextWord
		}
		return strings.ToLower("an") + space + nextWord
	})
}
