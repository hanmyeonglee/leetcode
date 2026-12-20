//go:build ignore

package main

import (
	"fmt"
	"reflect"
)

const (
	colorReset = "\033[0m"
	colorRed   = "\033[31m"
	colorGreen = "\033[32m"
)

type (
	Input  = [][]int
	Output = [][]int
)

func solution(input Input) Output {
	matrix := input
	m, n := len(matrix), len(matrix[0])
	colMx := make([]int, n)
	for j := 0; j < n; j++ {
		mx := 0
		for i := 0; i < m; i++ {
			if mx < matrix[i][j] {
				mx = matrix[i][j]
			}
		}

		colMx[j] = mx
	}

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if matrix[i][j] == -1 {
				matrix[i][j] = colMx[j]
			}
		}
	}

	return matrix
}

func inputToString(input Input) string {
	return fmt.Sprint(input)
}

func outputToString(output Output) string {
	return fmt.Sprint(output)
}

func compare(want, got Output) bool {
	return reflect.DeepEqual(want, got)
}

func test(idx int, input Input, want Output) {
	got := solution(input)
	color := colorRed
	if compare(want, got) {
		color = colorGreen
	}
	fmt.Printf("%s##### Test case %d #####\n", color, idx)
	fmt.Printf("Input: %s\n", inputToString(input))
	fmt.Printf("Want: %s\n", outputToString(want))
	fmt.Printf("Got: %s%s\n\n", outputToString(got), colorReset)
}

func main() {
	tests := []struct {
		input Input
		want  Output
	}{
		{Input{{1, 2, -1}, {4, -1, 6}, {7, 8, 9}}, Output{{1, 2, 9}, {4, 8, 6}, {7, 8, 9}}},
		{Input{{3, -1}, {5, 2}}, Output{{3, 2}, {5, 2}}},
	}

	for i, t := range tests {
		test(i, t.input, t.want)
	}
}
