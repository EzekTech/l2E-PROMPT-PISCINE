package main

import (
	"regexp"
	"strconv"
	"strings"
)

// ApplyCase handles (up), (low), (cap) with optional numeric arguments.
func ApplyCase(text string) string {
	// Normalize "(up, 2)" style into "(up,2)" so it's one token
	re := regexp.MustCompile(`\(\s*(up|low|cap)\s*,\s*(\d+)\s*\)`)
	text = re.ReplaceAllString(text, "($1,$2)")

	// Normalize "( up )" -> "(up)"
	re2 := regexp.MustCompile(`\(\s*(up|low|cap)\s*\)`)
	text = re2.ReplaceAllStringFunc(text, func(m string) string {
		inner := re2.FindStringSubmatch(m)
		return "(" + strings.ToLower(inner[1]) + ")"
	})

	words := strings.Fields(text)
	result := make([]string, 0, len(words))

	for i := 0; i < len(words); i++ {
		modifier, count, isModifier := parseModifier(words[i])
		if isModifier {
			applyToLastWords(result, modifier, count)
			continue
		}
		result = append(result, words[i])
	}

	return strings.Join(result, " ")
}

// parseModifier checks if a token is a case modifier and returns modifier name and count.
func parseModifier(token string) (string, int, bool) {
	re := regexp.MustCompile(`(?i)^\((up|low|cap)(?:,\s*(\d+))?\)$`)
	matches := re.FindStringSubmatch(token)
	if matches == nil {
		return "", 0, false
	}
	modifier := strings.ToLower(matches[1])
	count := 1
	if matches[2] != "" {
		n, err := strconv.Atoi(matches[2])
		if err == nil && n > 0 {
			count = n
		}
	}
	return modifier, count, true
}

// applyToLastWords applies a case transformation to the last `count` word tokens,
// skipping punctuation-only tokens.
func applyToLastWords(words []string, modifier string, count int) {
	isPunct := regexp.MustCompile(`^[.,!?:;]+$`)
	applied := 0
	for j := len(words) - 1; j >= 0 && applied < count; j-- {
		if isPunct.MatchString(words[j]) {
			continue
		}
		switch modifier {
		case "up":
			words[j] = strings.ToUpper(words[j])
		case "low":
			words[j] = strings.ToLower(words[j])
		case "cap":
			words[j] = capitalize(words[j])
		}
		applied++
	}
}

// capitalize uppercases the first letter and lowercases the rest.
func capitalize(word string) string {
	if word == "" {
		return word
	}
	return strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
}
