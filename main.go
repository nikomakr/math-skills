package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run . <filename>")
		os.Exit(1)
	}

	filename := os.Args[1]

	// Read data from file
	data, err := readDataFromFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err) // error explanation for invalid number or file read issues
		os.Exit(1)
	}

	if len(data) == 0 {
		fmt.Fprintln(os.Stderr, "Error: File imported but has no data in file") // error explanation for empty file
		os.Exit(1)
	}

	// Calculate statistics using functions from functions.go
	average := calculateAverage(data)
	median := calculateMedian(data)
	variance := calculateVariance(data, average)
	stdDev := calculateStandardDeviation(variance)

	// Print results (rounded to integers)
	fmt.Printf("Average: %d\n", roundToInt(average))
	fmt.Printf("Median: %d\n", roundToInt(median))
	fmt.Printf("Variance: %d\n", roundToInt(variance))
	fmt.Printf("Standard Deviation: %d\n", roundToInt(stdDev))
}

// readDataFromFile reads numbers from a file, one per line
func readDataFromFile(filename string) ([]float64, error) { // due to float64 return type of functions, we need to parse as float
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close() // defer file.Close() ensures that the file is closed when the function exits, preventing resource leaks

	var data []float64
	scanner := bufio.NewScanner(file) // bufio.NewScanner is used to read the file line by line, which is memory efficient for large files

	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()

		// Skip empty lines
		if line == "" {
			continue
		}

		// Parse the number
		num, err := strconv.ParseFloat(line, 64) // due to float64 return type of functions, we need to parse as float
		if err != nil {
			return nil, fmt.Errorf("invalid number on line %d: %s", lineNumber, line)
		}

		data = append(data, num) // append the parsed number to the data slice
	}
	// After the loop, we check for any errors that may have occurred during scanning. If there were any issues (like I/O errors), we return the error to the caller.
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return data, nil
}
