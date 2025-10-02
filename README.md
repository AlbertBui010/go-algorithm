# Go Solutions for LeetCode Problems

This repository contains Go solutions for various LeetCode problems. Each problem is organized in its own directory, named after the problem's title in lowercase with hyphens replacing spaces.

## Directory Structure

```
go-algorithm/
├── string/
│   ├── valid-palindrome/
│   │   ├── main.go
│   │   ├── main_test.go
│   │   └── README.md
│   ├── another-problem/
│   │   ├── main.go
│   │   ├── main_test.go
│   │   └── README.md
│   └── ...
└── ...
```

## Example Problem: Valid Palindrome

### Problem Description

Given a string, determine if it is a palindrome, considering only alphanumeric characters and ignoring cases.

### Solution

The solution is implemented in `main.go`:

```go
package main
import (
    "strings"
    "unicode"
)
func isPalindrome(s string) bool {
    var filtered []rune
    for _, r := range s {
        if unicode.IsLetter(r) || unicode.IsDigit(r) {
            filtered = append(filtered, unicode.ToLower(r))
        }
    }
    n := len(filtered)
    for i := 0; i < n/2; i++ {
        if filtered[i] != filtered[n-1-i] {
            return false
        }
    }
    return true
}
```

### Run test

To run the test, use the following command:

```bash
cd /path/to/your/problem
go test main_test.go main.go -v
```

Example:

```bash
cd string/valid-palindrome/
go test main_test.go main.go -v
```

## Contributing

Feel free to fork the repository and submit pull requests for new problems or improvements to existing solutions.

To contribute:

1. Fork the repository.
2. Create a new branch for your feature or bugfix.
3. Commit your changes.
4. Push to your branch.
5. Open a pull request.
