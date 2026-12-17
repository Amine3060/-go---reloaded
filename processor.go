package main

import (
	"strconv"
	"strings"
)

func convertHex(word string) string {
	number, err := strconv.ParseInt(word, 16, 64)
	if err != nil {
		return word
	}
	return strconv.FormatInt(number, 10)
}

func convertBin(word string) string {
	number, err := strconv.ParseInt(word, 2, 64)
	if err != nil {
		return word
	}
	return strconv.FormatInt(number, 10)
}

func processHex(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		if words[i] == "(hex)" {
			if i > 0 {
				words[i-1] = convertHex(words[i-1])
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return strings.Join(words, " ")
}

func processBin(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		if words[i] == "(bin)" {
			if i > 0 {
				words[i-1] = convertBin(words[i-1])
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return strings.Join(words, " ")
}

func processUp(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		if words[i] == "(up)!" || words[i] == "(up)" {
			if i > 0 {
				words[i-1] = strings.ToUpper(words[i-1])

				if words[i] == "(up)!" {
					words[i-1] += "!"
				}
			}

			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return strings.Join(words, " ")
}
