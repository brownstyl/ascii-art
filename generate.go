package main

import (
	"strings"
)

func GenerateArt(input string, banner map[rune][]string) string {

	if input == "" {
		return ""
	}
	if input == "\n" {
		return ""
	}

	if strings.ReplaceAll(input, "\\n", "") == "" {
		return strings.Repeat("\n", len(input)/2)
	}

	line := SplitInput(input)
	var res []string

	for _, ch := range line {

		if ch == "" {
			res = append(res, "")
			continue
		}

		if _, err := ValidateInput(ch); err != nil {
			return err.Error()
		}
		renderlines := RenderLine(ch, banner)

		res = append(res, renderlines...)

	}
	return strings.Join(res, "\n") + "\n"
}
