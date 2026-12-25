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
	Input  = []string
	Output = int
)

func solution(input Input) Output {
	details := input
	cnt := 0
	for _, detail := range details {
		t, d := detail[11], detail[12]
		if t >= '7' || t == '6' && d != '0' {
			cnt++
		}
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
		{Input{"7868190130M7522", "5303914400F9211", "9273338290F4010"}, 2},
		{Input{"1313579440F2036", "2921522980M5644"}, 0},
	}

	for i, t := range tests {
		test(i, t.input, t.want)
	}
}
