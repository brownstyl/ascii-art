package main

import "fmt"

func ValidateInput(input string) (rune, error) {
	if input == "" {
		return 0, nil
	}

	for i, ch := range input {
		if ch < 32 || ch > 126 {
			return ch, fmt.Errorf("character cannot be more or less than %q and %v", i, ch)
		}
	}
	return 0, nil

}
