package domain

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const AccountType = "account"

type Account struct {
	Name string
	Role string
}

func FindAccounts(accounts []Account, filter FindFilter) Found {
	matched := []Account{}
	for _, account := range accounts {
		account.Name = MaskEmails(account.Name)
		if hasEveryWord(account.Name, filter.Query) {
			matched = append(matched, account)
		}
	}
	slices.SortFunc(matched, func(a, b Account) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.Role, b.Role))
	})
	found := Found{Total: len(matched), Items: []map[string]any{}}
	for _, account := range matched[:min(len(matched), filter.Limit)] {
		found.Items = append(found.Items, map[string]any{"name": account.Name, "role": account.Role})
	}
	return found
}

func hasEveryWord(text, query string) bool {
	text = withoutAccents(text)
	for _, word := range strings.Fields(withoutAccents(query)) {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}

func withoutAccents(text string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.Is(unicode.Mn, r):
			return -1
		case r == 'đ':
			return 'd'
		}
		return r
	}, norm.NFD.String(strings.ToLower(text)))
}
