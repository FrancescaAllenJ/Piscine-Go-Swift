package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	baseFromLen := len(baseFrom)
	baseToLen := len(baseTo)

	num := 0

	for _, digit := range nbr {
		for i, b := range baseFrom {
			if rune(digit) == b {
				num = num*baseFromLen + i
				break
			}
		}
	}

	if num == 0 {
		return string(baseTo[0])
	}

	result := ""

	for num > 0 {
		remainder := num % baseToLen
		result = string(baseTo[remainder]) + result
		num /= baseToLen
	}

	return result
}
