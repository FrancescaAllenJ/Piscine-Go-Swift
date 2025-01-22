package piscine

func Iterativepower(nb, power int) int {
	if power < 0 {
		return 0
	}
	result := 1
	for power > 0 {
		result *= nb
		power--
	}
	return result
}
