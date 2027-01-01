package domain

import (
	"regexp"
	"unicode"

	eventdomain "github.com/u-huey/elc-go/internal/event/domain"
)

const (
	maxUntrustedRunes = 300
	minPhoneDigits    = 8
)

var (
	emailPattern  = regexp.MustCompile(`[^\s@]+\s*@\s*[^\s@]+`)
	phonePattern  = regexp.MustCompile(`\+?\p{Nd}(?:[^\p{Nd}\p{L}]{0,3}\p{Nd}){7,}`)
	mobilePattern = regexp.MustCompile(`(?:^|\P{Nd})(?:\+?84|0)[^\p{Nd}\p{L}]{0,3}[1-9](?:[^\p{Nd}\p{L}]{0,3}\p{Nd}){7,}`)
)

func CleanUntrusted(text string) string {
	clean := phonePattern.ReplaceAllStringFunc(emailPattern.ReplaceAllString(text, "[email]"), maskPhone)
	if runes := []rune(clean); len(runes) > maxUntrustedRunes {
		return string(runes[:maxUntrustedRunes])
	}
	return clean
}

func maskPhone(digits string) string {
	if mobilePattern.MatchString(digits) {
		return "[số]"
	}
	left := 0
	for _, r := range eventdomain.StripCapacities(digits) {
		if unicode.IsDigit(r) {
			left++
		}
	}
	if left >= minPhoneDigits {
		return "[số]"
	}
	return digits
}
