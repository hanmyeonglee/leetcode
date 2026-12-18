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
	Input  = [5]int
	Output = bool
)

func solution(input Input) Output {
	sx, sy, fx, fy, t := input[0], input[1], input[2], input[3], input[4]
	if sx == fx && sy == fy {
		if t == 1 {
			return false
		} else {
			return true
		}
	}

	dx, dy := fx-sx, fy-sy
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}

	return max(dx, dy) <= t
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
		{Input{2, 4, 7, 7, 6}, true},
		{Input{3, 1, 7, 3, 3}, false},
		{Input{1, 2, 1, 2, 1}, false},
		{Input{1, 1, 1, 1, 3}, true},
	}

	for i, t := range tests {
		test(i, t.input, t.want)
	}
}
