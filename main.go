package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	// Check if input and output file names are provided
	if len(os.Args) < 3 {
		log.Fatal("Please provide input and output file names as arguments.")
	}

	fileInput := os.Args[1]
	fileOutput := os.Args[2]

	// Read the contents of the input file
	data, err := os.ReadFile(fileInput)
	if err != nil {
		log.Fatal(err)
	}

	// Convert the file content to a string
	text := string(data)

	// Define the regex pattern to find words before markers like (cap, 6), (hex, 3), or (cap) without a number
	pattern := `\b(\w+(?:\s+\w+)*)\s*\((hex|bin|up|low|cap)(?:,\s*(\d+))?\)`
	regex := regexp.MustCompile(pattern)

	// Process the text and apply transformations
	processedText := regex.ReplaceAllStringFunc(text, func(match string) string {
		parts := regex.FindStringSubmatch(match)
		words := strings.Fields(parts[1])
		transformation := parts[2]
		number := 1
		if parts[3] != "" {
			number, _ = strconv.Atoi(parts[3])
		}
		if number > len(words) {
			number = len(words)
		}

		for i := len(words) - number; i < len(words); i++ {
			switch transformation {
			case "hex":
				decimalValue, err := strconv.ParseInt(words[i], 16, 64)
				if err == nil {
					words[i] = fmt.Sprintf("%d", decimalValue)
				}
			case "bin":
				decimalValue, err := strconv.ParseInt(words[i], 2, 64)
				if err == nil {
					words[i] = fmt.Sprintf("%d", decimalValue)
				}
			case "up":
				words[i] = strings.ToUpper(words[i])
			case "low":
				words[i] = strings.ToLower(words[i])
			case "cap":
				words[i] = strings.Title(strings.ToLower(words[i]))
			}
		}

		return strings.Join(words, " ")
	})

	// Handle special cases for ellipsis and multiple punctuation
	specialCasesRegex := regexp.MustCompile(`\s*(\.{3}|[!?]{1,})\s*`)
	textWithSpecialCases := specialCasesRegex.ReplaceAllStringFunc(processedText, func(match string) string {
		return strings.TrimSpace(match)
	})

	// Clean up spacing around punctuation, but avoid adding spaces around ellipses and similar groups
	cleanupRegex := regexp.MustCompile(`\s*([,.!?:;])\s*`)
	finalText := cleanupRegex.ReplaceAllStringFunc(textWithSpecialCases, func(match string) string {
		punct := strings.TrimSpace(match)
		if punct == "." || punct == "," || punct == "!" || punct == "?" || punct == ":" || punct == ";" {
			return punct + " "
		}
		return match
	})

	// Remove any space before punctuation except for ellipses
	finalText = regexp.MustCompile(`\s+([,.!?]+)`).ReplaceAllString(finalText, "$1")

	// Handle spaces around single quotes
	singleQuoteRegex := regexp.MustCompile(`\s*'\s*([^']*?)\s*'`)
	finalText = singleQuoteRegex.ReplaceAllString(finalText, "'$1'")

	// Handle the case where there are multiple words between quotes
	multipleWordsRegex := regexp.MustCompile(`'([^']+?)'`)
	finalText = multipleWordsRegex.ReplaceAllString(finalText, "'$1'")

	// New feature: Change "a" to "an" if the next word starts with a vowel or 'h'
	aToAnRegex := regexp.MustCompile(`\b(a)\s+([aeiouhAEIOUh])`)
	finalText = aToAnRegex.ReplaceAllString(finalText, "an $2")

	// Adjust spacing before single quotes
	finalText = regexp.MustCompile(`\s*:\s*'`).ReplaceAllString(finalText, ": '") // Ensuring space before the quote after a colon

	// Write the modified content to the output file
	err = os.WriteFile(fileOutput, []byte(finalText), 0o666)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("File processed successfully.")
}
