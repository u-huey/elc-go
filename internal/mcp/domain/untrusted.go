package domain

import "regexp"

const maxUntrustedRunes = 300

var (
	emailPattern = regexp.MustCompile(`[^\s@]+\s*@\s*[^\s@]+`)
	phonePattern = regexp.MustCompile(`\+?\p{Nd}(?:[^\p{Nd}\p{L}]{0,3}\p{Nd}){7,}`)
)

func CleanUntrusted(text string) string {
	clean := phonePattern.ReplaceAllString(emailPattern.ReplaceAllString(text, "[email]"), "[số]")
	if runes := []rune(clean); len(runes) > maxUntrustedRunes {
		return string(runes[:maxUntrustedRunes])
	}
	return clean
}
