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
	logs := input
	var year [101]int
	for _, log := range logs {
		b, d := log[0]-1950, log[1]-1950
		for b < d {
			year[b]++
			b++
		}
	}

	mx, mxYear := 0, 0
	for y := 0; y < 101; y++ {
		if year[y] > mx {
			mx = year[y]
			mxYear = y
		}
	}

	return mxYear + 1950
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
		{Input{{1993, 1999}, {2000, 2010}}, 1993},
		{Input{{1950, 1961}, {1960, 1971}, {1970, 1981}}, 1960},
	}

	for i, t := range tests {
		test(i, t.input, t.want)
	}
}
