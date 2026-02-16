package main

import (
	"math"
	"sort"
)

// calculateAverage returns the arithmetic mean of the dataset
func calculateAverage(data []float64) float64 {
	sum := 0.0
	for _, value := range data {
		sum += value
	}
	return sum / float64(len(data)) // we divide by the length of the data to get the average and it is important to convert it to float64 to avoid integer division
}

// calculateMedian returns the median of the dataset
func calculateMedian(data []float64) float64 {
	// Create a copy to avoid modifying original data
	sorted := make([]float64, len(data)) // we create a new slice called sorted with the same length as data, and then we copy the contents of data into sorted using copy function. This way, we can sort sorted without affecting the original data slice.
	copy(sorted, data)
	sort.Float64s(sorted) // sort.Float64s sorts the sorted slice in ascending order, which is necessary to find the median correctly. The median is the middle value of a sorted list, so we need to ensure that the data is sorted before we can calculate it.

	n := len(sorted) // We check if the number of elements n is even or odd. If n is even, we take the average of the two middle values (sorted[n/2-1] and sorted[n/2]). If n is odd, we simply return the middle value (sorted[n/2]).
	if n%2 == 0 {
		// Even number of elements: average of two middle values
		return (sorted[n/2-1] + sorted[n/2]) / 2.0 // why not by 2 instead of 2.0? Because we want to ensure that the division is done in floating-point arithmetic, which allows us to get a more accurate result when calculating the median for even numbers. If we were to divide by 2 (an integer), it would perform integer division, which could lead to truncation and loss of precision. By using 2.0 (a float), we ensure that the division is performed in floating-point arithmetic, giving us a more accurate median value.
	}
	// Odd number of elements: middle value
	return sorted[n/2]
}

// calculateVariance returns the variance of the dataset
func calculateVariance(data []float64, mean float64) float64 {
	sumSquaredDiff := 0.0
	for _, value := range data {
		diff := value - mean
		sumSquaredDiff += diff * diff
	}
	return sumSquaredDiff / float64(len(data))
}

// calculateStandardDeviation returns the standard deviation of the dataset by taking the square root of the variance. The standard deviation is a measure of how spread out the numbers in a dataset are, and it is calculated as the square root of the variance. By taking the square root, we bring the units back to the same scale as the original data, making it easier to interpret the variability in the dataset.
func calculateStandardDeviation(variance float64) float64 { //
	return math.Sqrt(variance)
}

// roundToInt rounds a float64 to the nearest integer
func roundToInt(value float64) int {
	return int(math.Round(value))
}
