package freq

import (
	"testing"
)

func equalRuneInMap(mapa, mapb map[rune]int) bool {
	if len(mapa) != len(mapb) {
		return false
	}

	for k, va := range mapa {
		vb, ok := mapb[k]
		if !ok || va != vb {
			return false
		}
	}
	return true
}

func TestCountRunes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  map[rune]int
	}{
		{
			name:  "test-1",
			input: "anagram",
			want: map[rune]int{
				'a': 3,
				'n': 1,
				'g': 1,
				'r': 1,
				'm': 1,
			},
		},
		{
			name:  "test-2",
			input: "grasshopper",
			want: map[rune]int{
				'g': 1,
				'r': 2,
				'a': 1,
				's': 2,
				'h': 1,
				'o': 1,
				'p': 2,
				'e': 1,
			},
		},
		{
			name:  "test3",
			input: "",
			want:  map[rune]int{},
		},
		{
			name:  "test4",
			input: "lll ssss ttt/",
			want: map[rune]int{
				'l': 3,
				's': 4,
				't': 3,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CountRunes(tt.input)
			if !equalRuneInMap(got, tt.want) {
				t.Fatalf("CountRunes(%s)=%#v, expected: %#v",
					tt.input,
					got,
					tt.want)
			}
		})
	}
}

func TestIsAnagram(t *testing.T) {
	tests := []struct {
		name     string
		inputA   string
		inputB   string
		expected bool
	}{
		{
			name:     "test1 IsAnagram",
			inputA:   "cinema",
			inputB:   "iceman",
			expected: true,
		},
		{
			name:     "test2 IsAnagram",
			inputA:   "hello",
			inputB:   "world",
			expected: false,
		},
		{
			name:     "test3 IsAnagram",
			inputA:   "mug",
			inputB:   "gum",
			expected: true,
		},
		{
			name:     "test4 IsAnagram",
			inputA:   "mug",
			inputB:   "gumm",
			expected: false,
		},
		{
			name:     "test5 IsAnagram",
			inputA:   "a b",
			inputB:   "ab",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsAnagram(tt.inputA, tt.inputB)
			if got != tt.expected {
				t.Fatalf("IsAnagram(%s,%s)=%t, expected: %t",
					tt.inputA,
					tt.inputB,
					got,
					tt.expected)
			}
		})
	}
}

func TestFirstUniqueRune(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expectedRune rune
		expectedBool bool
	}{
		{
			name:         "UniqueRuneTest1",
			input:        "abcd",
			expectedRune: 'a',
			expectedBool: true,
		},
		{
			name:         "UniqueRuneTest2",
			input:        "aabbccdd",
			expectedRune: 0,
			expectedBool: false,
		},
		{
			name:         "UniqueRuneTest3",
			input:        "aabbccd",
			expectedRune: 'd',
			expectedBool: true,
		},
		{
			name:         "UniqueRuneTest4",
			input:        "",
			expectedRune: 0,
			expectedBool: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := FirstUniqueRune(tt.input)
			if ok != tt.expectedBool || got != tt.expectedRune {
				t.Fatalf("FirstUniqueRune(%s)=(%#U,%t), expected (%#U,%t)",
					tt.input,
					got,
					ok,
					tt.expectedRune,
					tt.expectedBool)
			}
		})
	}
}
