package main

import "fmt"

func lengthOfLongestSubstring(s string) int {
	seen := make(map[rune]int)
	left := 0
	maxLen := 0

	for right, ch := range []rune(s) {
		if lastPos, ok := seen[ch]; ok && lastPos >= left {
			left = lastPos + 1
		}
		seen[ch] = right
		if right-left+1 > maxLen {
			maxLen = right - left + 1
		}
	}
	return maxLen
}

func main() {
	// Casos de prueba
	testCases := []struct {
		input    string
		expected int
	}{
		{"abcabcbb", 3},
		{"bbbbb", 1},
		{"pwwkew", 3},
		{"", 0},
		{" ", 1},
		{"dvdf", 3},
		{"abba", 2},
	}

	fmt.Println("Probando lengthOfLongestSubstring:")
	fmt.Println("====================================")

	for i, tc := range testCases {
		result := lengthOfLongestSubstring(tc.input)
		status := "✓"
		if result != tc.expected {
			status = "✗"
		}
		fmt.Printf("%s Test %d: input=\"%s\" -> resultado=%d, esperado=%d\n",
			status, i+1, tc.input, result, tc.expected)
	}
}
