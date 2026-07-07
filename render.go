package main

func RenderLine(input string, banner map[rune][]string) []string {
	res := []string{}

	for i := 0; i < 8; i++ {
		res1 := ""
		for _, ch := range input {
			res1 += banner[ch][i]
		}
		res = append(res, res1)
	}
	return res
}
