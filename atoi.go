package piscine

func Atoi(s string) int {
	if len(s) == 0 {
		return 0
	}

	sign := 1
	index := 0
	result := 0

	if s[0] == '-' {
		sign = -1
		index++
	} else if s[0] == '+' {
		index++
	}

	for ; index < len(s); index++ {
		if s[index] < '0' || s[index] > '9' {
			return 0
		}
		result = result*10 + int(s[index]-'0')
	}

	return result * sign
}
