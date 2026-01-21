package main

import "fmt"

func isValid(s string) bool {
	stack := []rune{}
	pairs := map[rune]rune{
		')': '(',
		']': '[',
		'}': '{',
	}

	for _, ch := range s {
		if ch == '(' || ch == '[' || ch == '{' {
			stack = append(stack, ch)
		} else {
			if len(stack) == 0 || stack[len(stack)-1] != pairs[ch] {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
	return len(stack) == 0
}

func main() {
	testCases := []struct {
		input    string
		expected bool
	}{
		{"()", true},
		{"()[]{}", true},
		{"(]", false},
		{"([)]", false},
		{"{[]}", true},
		{"", true},
		{"(((", false},
		{")))", false},
		{"([{}])", true},
		{"([)]", false},
	}

	for i, tc := range testCases {
		result := isValid(tc.input)
		status := "✓ PASS"
		if result != tc.expected {
			status = "✗ FAIL"
		}
		fmt.Printf("Test %d: %s - Input: %-10s Expected: %-5v Got: %-5v\n",
			i+1, status, fmt.Sprintf("\"%s\"", tc.input), tc.expected, result)
	}
}
