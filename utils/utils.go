package utils

import (
	"strings"
)

// Function to convert the last 'n' words in the slice to uppercase
func ApplyUppercase(words *[]string, numWords int) {
	for i := len(*words) - 1; i >= 0 && numWords > 0; i-- {
		(*words)[i] = strings.ToUpper((*words)[i])
		numWords--
	}
}

// Function to convert the last 'n' words in the slice to lowercase
func ApplyLowercase(words *[]string, numWords int) {
	for i := len(*words) - 1; i >= 0 && numWords > 0; i-- {
		(*words)[i] = strings.ToLower((*words)[i])
		numWords--
	}
}

// Function to capitalize the last 'n' words in the slice
func ApplyCapitalize(words *[]string, numWords int) {
	for i := len(*words) - 1; i >= 0 && numWords > 0; i-- {
		(*words)[i] = strings.Title((*words)[i])
		numWords--
	}
}
