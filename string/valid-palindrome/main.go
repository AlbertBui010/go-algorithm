package main

import "unicode"

// Solution 1 - Brute Force
// Ý tưởng:
//   - Duyệt qua toàn bộ string, lọc ra chỉ giữ chữ cái & số (digit/letter).
//   - Chuyển toàn bộ thành chữ thường.
//   - So sánh từ 2 đầu của mảng đã lọc.
//
// Time: O(n), Space: O(n)
func isPalindrome_BruteForce(s string) bool {
	var filtered []rune

	// B1: Lọc ký tự hợp lệ (letter hoặc digit) + convert về lowercase
	for _, ch := range s {
		if unicode.IsDigit(ch) || unicode.IsLetter(ch) {
			filtered = append(filtered, unicode.ToLower(ch))
		}
	}

	// B2: So sánh mảng filtered từ 2 đầu
	n := len(filtered)
	for i := 0; i < n/2; i++ {
		if filtered[i] != filtered[n-1-i] {
			return false
		}
	}
	return true
}

// Solution 2 - Two Pointer (tối ưu space)
// Ý tưởng:
//   - Không cần mảng phụ, dùng 2 con trỏ (trái/phải).
//   - Bỏ qua ký tự không hợp lệ.
//   - So sánh 2 ký tự trái-phải, nếu khác → false.
//   - Ngược lại, dịch con trỏ và tiếp tục.
//
// Time: O(n), Space: O(1)
func isPalindrom_TwoPointer(s string) bool {
	// Khởi tạo 2 con trỏ
	l, r := 0, len(s)-1

	// Lặp tới khi 2 con trỏ gặp nhau
	for l < r {
		// Di chuyển con trỏ trái tới ký tự hợp lệ
		for l < r && !isAlphaNum(rune(s[l])) {
			l++
		}

		// Di chuyển con trỏ phải tới ký tự hợp lệ
		for l < r && !isAlphaNum(rune(s[r])) {
			r--
		}

		// So sánh ký tự trái và phải (sau khi convert lowercase)
		if toLower(rune(s[l])) != toLower(rune(s[r])) {
			return false
		}
		l++
		r--
	}
	return true
}

// Solution 3 - Two Pointer (tối ưu hơn Solution 2)
// Khác biệt:
//   - Thay vì dùng vòng while lồng nhau,
//     ta dùng "continue" để bỏ qua ký tự không hợp lệ nhanh hơn.
//
// Time: O(n), Space: O(1)
func isPalindrom_TwoPointer_V1(s string) bool {
	l, r := 0, len(s)-1

	for l < r {
		// Nếu ký tự trái không hợp lệ → bỏ qua
		if !isAlphaNum(rune(s[l])) {
			l++
			continue
		}

		// Nếu ký tự phải không hợp lệ → bỏ qua
		if !isAlphaNum(rune(s[r])) {
			r--
			continue
		}

		// Nếu khác nhau sau khi convert lowercase → không phải palindrome
		if toLower(rune(s[l])) != toLower(rune(s[r])) {
			return false
		}

		// Dịch cả 2 con trỏ
		l++
		r--
	}
	return true
}

// Hàm kiểm tra ký tự có phải chữ hoặc số không
func isAlphaNum(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9')
}

// Hàm convert ký tự uppercase thành lowercase
// (thay vì dùng unicode.ToLower cho nhanh hơn)
func toLower(ch rune) rune {
	if ch >= 'A' && ch <= 'Z' {
		return ch + 32
	}
	return ch
}

func main() {
	// Có thể test ở đây:
	// fmt.Println(isPalindrome_BruteForce("A man, a plan, a canal: Panama")) // true
	// fmt.Println(isPalindrom_TwoPointer("race a car")) // false
	// fmt.Println(isPalindrom_TwoPointer_V1(" ")) // true
}
