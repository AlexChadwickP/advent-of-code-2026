package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func appendDigit(d string, i string) string {
	if i == "0" {
		return d
	}

	return i + d
}

func multiply(d string, i string) string {
	dInt, err := strconv.Atoi(d)
	if err != nil {
		panic(err)
	}

	iInt, err := strconv.Atoi(i)
	if err != nil {
		panic(err)
	}

	return strconv.Itoa(dInt * iInt)
}

func divide(d string, i string) string {
	dInt, err := strconv.Atoi(d)
	if err != nil {
		panic(err)
	}
	iInt, err := strconv.Atoi(i)
	if err != nil {
		panic(err)
	}

	return strconv.Itoa(iInt / dInt)
}

func replace(old string, new string, i string) string {
	return strings.ReplaceAll(i, old, new)
}

func deleteLast(i string) string {
	if len(i) <= 1 {
		return "0"
	}

	return i[0 : len(i)-1]
}

func asOctal(i string) string {
	iInt, err := strconv.Atoi(i)
	if err != nil {
		panic(err)
	}

	return strconv.FormatInt(int64(iInt), 8)
}

type ButtonType int

const (
	Multiply ButtonType = iota
	Divide
	Replace
	DeleteLast
	AsOctal
	Append
)

type Button struct {
	Type   ButtonType
	Values []string
}

func getButtonType(s string) ButtonType {
	switch {
	case strings.Contains(s, "*"):
		return Multiply
	case strings.Contains(s, "/"):
		return Divide
	case strings.Contains(s, "->"):
		return Replace
	case strings.Contains(s, "bksp"):
		return DeleteLast
	case strings.Contains(s, "oct"):
		return AsOctal
	default:
		return Append
	}
}

func extractNumbers(s string) []string {
	re := regexp.MustCompile(`\d+`)
	numbers := []string{}

	for _, match := range re.FindAllStringSubmatch(s, -1) {
		numbers = append(numbers, match...)
	}

	return numbers
}

func splitInput(s string) []Button {
	tokens := strings.Fields(s)
	buttons := make([]Button, 0, len(tokens))

	for _, token := range tokens {
		buttons = append(buttons, Button{getButtonType(token), extractNumbers(token)})
	}

	return buttons
}

func applyButton(button Button, current string) string {
	switch button.Type {
	case Append:
		return appendDigit(button.Values[0], current)
	case Multiply:
		return multiply(button.Values[0], current)
	case Divide:
		return divide(button.Values[0], current)
	case Replace:
		return replace(button.Values[0], button.Values[1], current)
	case DeleteLast:
		return deleteLast(current)
	case AsOctal:
		return asOctal(current)
	default:
		panic("unknown button type")
	}
}

func explore(current string, pressesUsed int, buttons []Button, seen map[int]struct{}) {
	value, err := strconv.Atoi(current)
	if err != nil {
		panic(err)
	}

	seen[value] = struct{}{}

	if pressesUsed == 3 {
		return
	}

	current = strconv.Itoa(value)

	for _, button := range buttons {
		next := applyButton(button, current)
		if next == "" {
			panic(fmt.Sprintf(
				"empty result: button=%+v current=%q press=%d",
				button, current, pressesUsed+1,
			))
		}

		explore(next, pressesUsed+1, buttons, seen)
	}
}

func part1(input string) int {
	buttons := splitInput(input)
	seen := make(map[int]struct{})

	explore("0", 0, buttons, seen)

	sum := 0

	for value := range seen {
		sum += value
	}

	return sum
}

func explore2(current string, buttons []Button, seen map[int]struct{}) {
	value, err := strconv.Atoi(current)
	if err != nil {
		panic(err)
	}

	if value > 9999 {
		return
	}

	if _, exists := seen[value]; exists {
		return
	}

	seen[value] = struct{}{}
	current = strconv.Itoa(value)

	for _, button := range buttons {
		next := applyButton(button, current)

		explore2(next, buttons, seen)
	}
}

func part2(input string) int {
	buttons := splitInput(input)
	seen := make(map[int]struct{})

	explore2("0", buttons, seen)

	sum := 0

	for value := range seen {
		sum += value
	}

	return sum
}
