// Package processor handles all text transformation rules for go-reloaded.
package processor

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Process applies all transformation rules to the input text and returns the result.
func Process(text string) string {
	text = applyWordModifiers(text)
	text = applyPunctuationSpacing(text)
	text = applyQuoteFormatting(text)
	text = applyArticleCorrection(text)
	return text
}

// normModPattern collapses spaces inside "(mod, N)" so it becomes a single token.
var normModPattern = regexp.MustCompile(`(?i)\(\s*(up|low|cap)\s*,\s*(\d+)\s*\)`)

func normalizeModifiers(text string) string {
	return normModPattern.ReplaceAllStringFunc(text, func(m string) string {
		sub := normModPattern.FindStringSubmatch(m)
		return "(" + strings.ToLower(sub[1]) + "," + sub[2] + ")"
	})
}

var singleModPattern = regexp.MustCompile(`(?i)^\((up|low|cap|hex|bin)\)$`)
var numericModPattern = regexp.MustCompile(`(?i)^\((up|low|cap),(\d+)\)$`)

func isModifier(s string) bool {
	return singleModPattern.MatchString(s) || numericModPattern.MatchString(s)
}

func parseModifier(s string) (string, int) {
	if m := numericModPattern.FindStringSubmatch(s); m != nil {
		count, _ := strconv.Atoi(m[2])
		return strings.ToLower(m[1]), count
	}
	if m := singleModPattern.FindStringSubmatch(s); m != nil {
		return strings.ToLower(m[1]), 1
	}
	return "", 1
}

// applyWordModifiers processes all (hex), (bin), (up), (low), (cap) modifier tags.
func applyWordModifiers(text string) string {
	text = normalizeModifiers(text)
	tokens := strings.Fields(text)
	result := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if isModifier(token) {
			mod, count := parseModifier(token)
			result = applyModToResult(result, mod, count)
		} else {
			result = append(result, token)
		}
	}
	return strings.Join(result, " ")
}

func applyModToResult(result []string, mod string, count int) []string {
	start := len(result) - count
	if start < 0 {
		start = 0
	}
	for i := start; i < len(result); i++ {
		switch mod {
		case "up":
			result[i] = strings.ToUpper(result[i])
		case "low":
			result[i] = strings.ToLower(result[i])
		case "cap":
			result[i] = capitalizeWord(result[i])
		case "hex":
			result[i] = convertHex(result[i])
		case "bin":
			result[i] = convertBin(result[i])
		}
	}
	return result
}

func capitalizeWord(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func convertHex(s string) string {
	val, err := strconv.ParseInt(s, 16, 64)
	if err != nil {
		return s
	}
	return strconv.FormatInt(val, 10)
}

func convertBin(s string) string {
	val, err := strconv.ParseInt(s, 2, 64)
	if err != nil {
		return s
	}
	return strconv.FormatInt(val, 10)
}

var (
	punctBeforePattern = regexp.MustCompile(`\s+([,!?:;.]+)`)
	// only add a space when punctuation is followed by a non-space _and_ that
	// next character is *not* punctuation itself. this prevents sequences such
	// as "..." or "!!" being split into ".. ." or "! !".
	punctAfterPattern = regexp.MustCompile(`([,!?:;.]+)([^\s,!?:;.])`)
)

// applyPunctuationSpacing formats punctuation: no space before, one space after.
func applyPunctuationSpacing(text string) string {
	text = punctBeforePattern.ReplaceAllString(text, "$1")
	text = punctAfterPattern.ReplaceAllString(text, "$1 $2")
	return text
}

var quotePattern = regexp.MustCompile(`'\s*(.*?)\s*'`)

// applyQuoteFormatting trims spaces inside single-quoted sections.
func applyQuoteFormatting(text string) string {
	return quotePattern.ReplaceAllStringFunc(text, func(match string) string {
		sub := quotePattern.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		return "'" + strings.TrimSpace(sub[1]) + "'"
	})
}

var articlePattern = regexp.MustCompile(`(?i)\b(a)\s+([aeiouh]\w*)`)

// applyArticleCorrection replaces "a" with "an" before words starting with a vowel or 'h'.
func applyArticleCorrection(text string) string {
	return articlePattern.ReplaceAllStringFunc(text, func(match string) string {
		parts := articlePattern.FindStringSubmatch(match)
		if len(parts) < 3 {
			return match
		}
		article, following := parts[1], parts[2]
		an := "an"
		if article == "A" {
			an = "An"
		}
		return an + " " + following
	})
}
