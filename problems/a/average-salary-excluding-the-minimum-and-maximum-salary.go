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
	Input  = []int
	Output = float64
)

func solution(input Input) Output {
	salary := input
	var (
		mx int = salary[0]
		mn int = salary[0]
		sm int = 0
		n  int = len(salary)
	)
	for _, s := range salary {
		sm += s
		if s > mx {
			mx = s
		}
		if s < mn {
			mn = s
		}
	}

	return float64(sm-mx-mn) / float64(n-2)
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
		{Input{4000, 3000, 1000, 2000}, 2500.0},
		{Input{1000, 2000, 3000}, 2000.0},
	}

	for i, t := range tests {
		test(i, t.input, t.want)
	}
}
