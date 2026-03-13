package main

import (
	"fmt"
	"regexp"
	"strconv"
)

// ApplyHex replaces every word before (hex) with its decimal equivalent.
func ApplyHex(text string) string {
	re := regexp.MustCompile(`(?i)(\w+)\s+\(hex\)`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		inner := re.FindStringSubmatch(match)
		if len(inner) < 2 {
			return match
		}
		val, err := strconv.ParseInt(inner[1], 16, 64)
		if err != nil {
			return match
		}
		return fmt.Sprintf("%d", val)
	})
}

// ApplyBin replaces every word before (bin) with its decimal equivalent.
func ApplyBin(text string) string {
	re := regexp.MustCompile(`(?i)(\w+)\s+\(bin\)`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		inner := re.FindStringSubmatch(match)
		if len(inner) < 2 {
			return match
		}
		val, err := strconv.ParseInt(inner[1], 2, 64)
		if err != nil {
			return match
		}
		return fmt.Sprintf("%d", val)
	})
}
