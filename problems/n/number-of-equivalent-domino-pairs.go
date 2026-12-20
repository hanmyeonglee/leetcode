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
	Output = int
)

func solution(input Input) Output {
	dominoes := input
	var c [100]int
	for _, domino := range dominoes {
		x, y := domino[0], domino[1]
		if x > y {
			x, y = y, x
		}

		c[x*10+y] += 1
	}

	cnt := 0
	for _, n := range c {
		cnt += (n * (n - 1)) >> 1
	}

	return cnt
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
		{Input{{1, 2}, {2, 1}, {3, 4}, {5, 6}}, 1},
		{Input{{1, 2}, {1, 2}, {1, 1}, {1, 2}, {2, 2}}, 3},
	}

	for i, t := range tests {
		test(i, t.input, t.want)
	}
}
