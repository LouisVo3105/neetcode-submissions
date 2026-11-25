func isValidSudoku(board [][]byte) bool {
    // Row check
    for i := 0; i < 9; i++ {
        seen := map[byte]bool{}
        for j := 0; j < 9; j++ {
            c := board[i][j]
            if c == '.' {
                continue
            }
            if seen[c] {
                return false
            }
            seen[c] = true
        }
    }

    // Column check
    for j := 0; j < 9; j++ {
        seen := map[byte]bool{}
        for i := 0; i < 9; i++ {
            c := board[i][j]
            if c == '.' {
                continue
            }
            if seen[c] {
                return false
            }
            seen[c] = true
        }
    }

    // 3x3 check
    for bi := 0; bi < 9; bi += 3 {
        for bj := 0; bj < 9; bj += 3 {
            seen := map[byte]bool{}
            for i := bi; i < bi+3; i++ {
                for j := bj; j < bj+3; j++ {
                    c := board[i][j]
                    if c == '.' {
                        continue
                    }
                    if seen[c] {
                        return false
                    }
                    seen[c] = true
                }
            }
        }
    }
    return true
}