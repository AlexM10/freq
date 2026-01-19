package freq

import (
	"strings"
	"unicode"
)

func onlyLetters(s string) string {
	var stringB strings.Builder
	stringB.Grow(len(s))
	for _, r := range s {
		if unicode.IsLetter(r) {
			stringB.WriteRune(r)
		}
	}
	return stringB.String()
}

func CountRunes(s string) map[rune]int {
	normalizedString := onlyLetters(s)
	counts := make(map[rune]int, len(normalizedString))
	for _, r := range normalizedString {
		counts[r]++
	}
	return counts
}

func IsAnagram(a, b string) bool {
	na := onlyLetters(a)
	nb := onlyLetters(b)
	if len([]rune(na)) != len([]rune(nb)) {
		return false
	}
	counts := CountRunes(na)
	for _, r := range nb {
		n, ok := counts[r]
		if !ok {
			return false
		}
		n--
		if n < 0 {
			return false
		}
		if n == 0 {
			delete(counts, r)
		} else {
			counts[r] = n
		}
	}

	return len(counts) == 0
}

func FirstUniqueRune(s string) (rune, bool) {
	letters := CountRunes(s)
	for _, r := range s {
		if unicode.IsLetter(r) && letters[r] == 1 {
			return r, true
		}
	}
	return 0, false
}
