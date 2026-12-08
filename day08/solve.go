package main

import "math"

func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}

	return string(r)
}

func extendPassword(currentPassword string, n int) string {
	var extension = currentPassword[n-1 : (n*2)-1]

	return currentPassword + reverse(extension)
}

func getFinalPassword(seed string, start int, length int) string {
	minLength := start + length
	password := seed

	for i := 1; len(password) < minLength; i++ {
		password = extendPassword(password, i)
	}

	return password
}

func extractPassword(password string, start int, length int) string {
	return password[start-1 : start+length-1]
}

// dceacbed
func solvePart1(seed string, start int, length int) string {
	password := getFinalPassword(seed, start, length)
	return extractPassword(password, start, length)
}

func part1(input string) string {
	return solvePart1("nvwdmbkh", 1240, 16)
}

func charAt(seed string, pos int64) byte {
	seedLen := int64(len(seed))

	for pos >= seedLen {
		n := int64(math.Sqrt(2 * float64(pos-seedLen)))

		for seedLen+n*(n+1)/2 <= pos {
			n++
		}

		for seedLen+n*(n-1)/2 > pos {
			n--
		}

		previousLen := seedLen + n*(n-1)/2
		offset := pos - previousLen

		pos = 2*n - 2 - offset
	}

	return seed[int(pos)]
}

func solvePart2(seed string, start int64, length int) string {
	result := make([]byte, length)

	for i := range result {
		result[i] = charAt(seed, start-1+int64(i))
	}

	return string(result)
}

func part2(input string) string {
	return solvePart2("nvwdmbkh", 1240+100000000000000, 16)
}
