package main

import "testing"

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"A man, a plan, a canal: Panama", true},
		{"race a car", false},
		{" ", true},                  // empty string after filtering
		{"0P", false},                // digit vs letter
		{"abba", true},               // simple palindrome
		{"abcba", true},              // odd length palindrome
		{"abc", false},               // not palindrome
		{"No lemon, no melon", true}, // classic palindrome phrase
	}

	funcs := []struct {
		name string
		f    func(string) bool
	}{
		{"BruteForce", isPalindrome_BruteForce},
		{"TwoPointer", isPalindrom_TwoPointer},
		{"TwoPointerV1", isPalindrom_TwoPointer_V1},
	}

	for _, fn := range funcs {
		for _, tt := range tests {
			t.Run(fn.name+"_"+tt.input, func(t *testing.T) {
				got := fn.f(tt.input)
				if got != tt.expected {
					t.Errorf("%s(%q) = %v; want %v", fn.name, tt.input, got, tt.expected)
				}
			})
		}
	}
}
