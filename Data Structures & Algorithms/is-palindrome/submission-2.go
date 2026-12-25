var lut = func() [256]byte {
    var t [256]byte

    for c := byte('0'); c <= '9'; c++ {
        t[c] = c
    }

    for c := byte('a'); c <= 'z'; c++ {
        t[c] = c
        t[c-32] = c
    }

    return t
}()

func isPalindrome(s string) bool {
    l, r := 0, len(s)-1

    for l < r {
        a := lut[s[l]]
        if a == 0 {
            l++
            continue
        }

        b := lut[s[r]]
        if b == 0 {
            r--
            continue
        }

        if a != b {
            return false
        }

        l++
        r--
    }

    return true
}