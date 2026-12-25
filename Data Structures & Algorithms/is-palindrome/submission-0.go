func isPalindrome(s string) bool {
	l,r := 0, len(s) - 1

	for l < r {
		for l < r && !checkPalind(rune(s[l])){
			l++
		}
		for r > l && !checkPalind(rune(s[r])){
			r--
		}
		if unicode.ToLower(rune(s[l])) != unicode.ToLower(rune(s[r])){
			return false
		}
		l++
		r--
	}
	return true
}

func checkPalind(c rune) bool{
	return unicode.IsLetter(c) || unicode.IsDigit(c)
}