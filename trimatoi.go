package piscine

func TrimAtoi(s string) int {
	var result int
	sign := 1
	started := false

	for i := 0; i < len(s); i++ {
		if s[i] == '-' && !started {
			sign = -1
			started = true
			continue
		}

		if s[i] >= '0' && s[i] <= '9' {
			result = result*10 + int(s[i]-'0')
			started = true
		}

		if started && (s[i] < '0' || s[i] > '9') {
			continue
		}
	}
	return result * sign
}
