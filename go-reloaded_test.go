package main

import (
	"os"
	"testing"
	"io/ioutil"
	"strings"
	"os/exec"
)

// Utility function to run the program with input/output files
func runProgram(t *testing.T, inputFile, outputFile string) {
	cmd := exec.Command("go", "run", "main.go", inputFile, outputFile)
	err := cmd.Run()
	if err != nil {
		t.Fatalf("Program failed to run: %v", err)
	}
}

// Utility function to compare the output file to the expected content
func compareFiles(t *testing.T, outputFile, expected string) {
	content, err := ioutil.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read result file: %v", err)
	}

	resultText := strings.TrimSpace(string(content))
	expectedText := strings.TrimSpace(expected)

	if resultText != expectedText {
		t.Fatalf("Output mismatch:\nExpected: %v\nGot: %v", expectedText, resultText)
	}
}

// Test case 1
func TestSample1(t *testing.T) {
	inputText := "If I make you BREAKFAST IN BED (low, 3) just say thank you instead of: how (cap) did you get in my house (up, 2) ?"
	expectedOutput := "If I make you breakfast in bed just say thank you instead of: How did you get in MY HOUSE?"

	inputFile := "sample1.txt"
	outputFile := "result1.txt"

	// Write input to the sample file
	err := ioutil.WriteFile(inputFile, []byte(inputText), 0666)
	if err != nil {
		t.Fatalf("Failed to write input file: %v", err)
	}

	// Run the program
	runProgram(t, inputFile, outputFile)

	// Compare output
	compareFiles(t, outputFile, expectedOutput)

	// Cleanup
	os.Remove(inputFile)
	os.Remove(outputFile)
}

// Test case 2
func TestSample2(t *testing.T) {
	inputText := "I have to pack 101 (bin) outfits. Packed 1a (hex) just to be sure"
	expectedOutput := "I have to pack 5 outfits. Packed 26 just to be sure"

	inputFile := "sample2.txt"
	outputFile := "result2.txt"

	// Write input to the sample file
	err := ioutil.WriteFile(inputFile, []byte(inputText), 0666)
	if err != nil {
		t.Fatalf("Failed to write input file: %v", err)
	}

	// Run the program
	runProgram(t, inputFile, outputFile)

	// Compare output
	compareFiles(t, outputFile, expectedOutput)

	// Cleanup
	os.Remove(inputFile)
	os.Remove(outputFile)
}

// Test case 3
func TestSample3(t *testing.T) {
	inputText := "Don not be sad ,because sad backwards is das . And das not good"
	expectedOutput := "Don not be sad, because sad backwards is das. And das not good"

	inputFile := "sample3.txt"
	outputFile := "result3.txt"

	// Write input to the sample file
	err := ioutil.WriteFile(inputFile, []byte(inputText), 0666)
	if err != nil {
		t.Fatalf("Failed to write input file: %v", err)
	}

	// Run the program
	runProgram(t, inputFile, outputFile)

	// Compare output
	compareFiles(t, outputFile, expectedOutput)

	// Cleanup
	os.Remove(inputFile)
	os.Remove(outputFile)
}

// Test case 4
func TestSample4(t *testing.T) {
	inputText := "harold wilson (cap, 2) : ' I am a optimist ,but a optimist who carries a raincoat . '"
	expectedOutput := "Harold Wilson: 'I am an optimist, but an optimist who carries a raincoat.'"

	inputFile := "sample4.txt"
	outputFile := "result4.txt"

	// Write input to the sample file
	err := ioutil.WriteFile(inputFile, []byte(inputText), 0666)
	if err != nil {
		t.Fatalf("Failed to write input file: %v", err)
	}

	// Run the program
	runProgram(t, inputFile, outputFile)

	// Compare output
	compareFiles(t, outputFile, expectedOutput)

	// Cleanup
	os.Remove(inputFile)
	os.Remove(outputFile)
}

func TestSample5(t *testing.T) {
	inputText := "it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair."
	expectedOutput := "It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair."

	inputFile := "sample5.txt"
	outputFile := "result5.txt"

	err := ioutil.WriteFile(inputFile, []byte(inputText), 0666)
	if err != nil {
		t.Fatalf("Failed to write input file: %v", err)
	}

	runProgram(t, inputFile, outputFile)
	compareFiles(t, outputFile, expectedOutput)

	os.Remove(inputFile)
	os.Remove(outputFile)
}

func TestSample6(t *testing.T) {
	inputText := "Simply add 42 (hex) and 10 (bin) and you will see the result is 68."
	expectedOutput := "Simply add 66 and 2 and you will see the result is 68."

	inputFile := "sample6.txt"
	outputFile := "result6.txt"

	err := ioutil.WriteFile(inputFile, []byte(inputText), 0666)
	if err != nil {
		t.Fatalf("Failed to write input file: %v", err)
	}

	runProgram(t, inputFile, outputFile)
	compareFiles(t, outputFile, expectedOutput)

	os.Remove(inputFile)
	os.Remove(outputFile)
}

func TestSample7(t *testing.T) {
	inputText := "There is no greater agony than bearing a untold story inside you."
	expectedOutput := "There is no greater agony than bearing an untold story inside you."

	inputFile := "sample7.txt"
	outputFile := "result7.txt"

	err := ioutil.WriteFile(inputFile, []byte(inputText), 0666)
	if err != nil {
		t.Fatalf("Failed to write input file: %v", err)
	}

	runProgram(t, inputFile, outputFile)
	compareFiles(t, outputFile, expectedOutput)

	os.Remove(inputFile)
	os.Remove(outputFile)
}

func TestSample8(t *testing.T) {
	inputText := "Punctuation tests are ... kinda boring ,what do you think ?"
	expectedOutput := "Punctuation tests are... kinda boring, what do you think?"

	inputFile := "sample7.txt"
	outputFile := "result7.txt"

	err := ioutil.WriteFile(inputFile, []byte(inputText), 0666)
	if err != nil {
		t.Fatalf("Failed to write input file: %v", err)
	}

	runProgram(t, inputFile, outputFile)
	compareFiles(t, outputFile, expectedOutput)

	os.Remove(inputFile)
	os.Remove(outputFile)
}

