package piscine

func Split(s, sep string) []string {
    var result []string
    var temp string
    i := 0
    
    for i < len(s) {
        if len(s)-i >= len(sep) && s[i:i+len(sep)] == sep {
            result = append(result, temp)
            temp = ""
            i += len(sep)
        } else {
            temp += string(s[i])
            i++
        }
    }
    result = append(result, temp)
    
    return result
}
