var lut = func() (t [256]byte) {
    for c := byte('0'); c <= '9'; c++ {
        t[c] = c
    }

    for c := byte('a'); c <= 'z'; c++ {
        t[c] = c
        t[c-32] = c
    }

    return
}()

func isPalindrome(s string) bool {
    l, r := 0, len(s)-1

    for l < r {
        a, b := lut[s[l]], lut[s[r]]

        if a == b {
            l++
            r--
        } else if a == 0 {
            l++
        } else if b == 0 {
            r--
        } else {
            return false
        }
    }

    return true
}