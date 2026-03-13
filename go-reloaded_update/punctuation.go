package main

import (
	"regexp"
	"strings"
)

// FixPunctuation applies all punctuation formatting rules.
func FixPunctuation(text string) string {
	text = fixStandardPunctuation(text)
	text = fixEllipsisAndGroups(text)
	text = fixSingleQuotes(text)
	return text
}

// fixStandardPunctuation ensures .,!?:; are close to the previous word and spaced from the next.
func fixStandardPunctuation(text string) string {
	re := regexp.MustCompile(`\s+([.,!?:;]+)`)
	text = re.ReplaceAllString(text, "$1")

	re2 := regexp.MustCompile(`([.,!?:;]+)(\s*)([^\s.,!?:;'"\n])`)
	text = re2.ReplaceAllString(text, "$1 $3")

	return text
}

// fixEllipsisAndGroups collapses spaced punctuation groups e.g. ". . ." -> "..."
func fixEllipsisAndGroups(text string) string {
	re := regexp.MustCompile(`([.,!?:;])\s+([.,!?:;])`)
	for re.MatchString(text) {
		text = re.ReplaceAllString(text, "$1$2")
	}
	return text
}

// fixSingleQuotes ensures 'word' has no spaces inside the quotes.
func fixSingleQuotes(text string) string {
	re := regexp.MustCompile(`'\s+(.+?)\s+'`)
	text = re.ReplaceAllStringFunc(text, func(match string) string {
		inner := re.FindStringSubmatch(match)
		if len(inner) < 2 {
			return match
		}
		return "'" + strings.TrimSpace(inner[1]) + "'"
	})
	return text
}
