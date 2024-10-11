package main

import (
	"fmt"
	"log"
	"os"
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

	// Split the content into words by spaces
	words := strings.Split(text, " ")

	var resultWords []string

	// Iterate through the words and replace hex/bin with decimal equivalents
	for i := 0; i < len(words); i++ {
		if words[i] == "(hex)" {
			// Get the hexadecimal value from the word before "(hex)"
			hexValue := words[i-1]

			// Convert the hex value to decimal (handle errors)
			decimalValue, err := strconv.ParseInt(hexValue, 16, 64)
			if err != nil {
				log.Fatalf("Failed to parse hexadecimal value: %v", err)
			}

			// Replace the hexadecimal value with its decimal equivalent
			resultWords[len(resultWords)-1] = fmt.Sprintf("%d", decimalValue)

		} else if words[i] == "(bin)" {
			// Get the binary value from the word before "(bin)"
			binValue := words[i-1]

			// Convert the binary value to decimal (base 2)
			decimalValue, err := strconv.ParseInt(binValue, 2, 64)
			if err != nil {
				log.Fatalf("Failed to parse binary value '%s': %v", binValue, err)
			}

			// Replace the binary value with its decimal equivalent
			resultWords[len(resultWords)-1] = fmt.Sprintf("%d", decimalValue)
		} else if words[i] == "(up)" {
			wordToUpper := words[i-1]
			upperWord := strings.ToUpper(wordToUpper)
			resultWords[len(resultWords)-1] = upperWord

		} else if words[i] == "(low)" {
			wordToLower := words[i-1]
			lowerWord := strings.ToLower(wordToLower)
			resultWords[len(resultWords)-1] = lowerWord
		} else if words[i] == "(cap)" {
			wordToCap := words[i-1]
			capWord := strings.Title(wordToCap)
			resultWords[len(resultWords)-1] = capWord
		} else if strings.HasPrefix(words[i], "(cap, ") {
            // Ensure that we have a next word and it ends with ")"
            if i+1 < len(words) {
                // Combine the current and next word
                capArg := words[i] + " " + words[i+1]
                
                // Extract the number
                numStr := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(capArg, "(cap,"), ")"))
                // Split the number part in case of a comma
                numParts := strings.Split(numStr, ",")
                if len(numParts) == 2 {
                    numStr = strings.TrimSpace(numParts[1])
                } else {
                    log.Fatalf("Invalid format for (cap, n): %s", capArg)
                }
        
                n, err := strconv.Atoi(numStr)
                if err != nil {
                    log.Fatalf("Failed to parse number from (cap, n): %v", err)
                }
        
                // Make sure we have enough words to capitalize
                if len(resultWords) < n {
                    log.Fatalf("Not enough words to capitalize the last %d words.", n)
                }
        
                // Capitalize the last n words
                for j := 1; j <= n; j++ {
                    resultWords[len(resultWords)-j] = strings.Title(resultWords[len(resultWords)-j])
                }
        
                // Skip the next word since we've already processed it
                i++
            } else {
                log.Fatalf("Invalid format for (cap, n): %s", words[i])
            }
        } else {
			resultWords = append(resultWords, words[i])
		}
	}

	// Join the modified words back into a single string
	result := strings.Join(resultWords, " ")

	// Write the modified content to the output file
	err = os.WriteFile(fileOutput, []byte(result), 0o666)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("File processed successfully.")
}
