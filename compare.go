package piscine

func Compare(a, b string) int {
    if a == b {
        return 0
    }

    for i := 0; i < len(a) && i < len(b); i++ {
        if a[i] < b[i] {
            return -1
        } else if a[i] > b[i] {
            return 1
        }
    }

    // If one string is a prefix of the other
    if len(a) < len(b) {
        return -1
    }
    return 1
}