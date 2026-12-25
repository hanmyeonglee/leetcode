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
	Input = struct {
		bottom  int
		top     int
		special []int
	}
	Output = int
)

func solution(input Input) Output {
	bottom, top, special := input.bottom, input.top, input.special
	bottom, top = bottom-1, top+1
	n := len(special) + 2
	bs := make([][2]int, n)
	d := top - bottom + 1
	process := func(f int) {
		idx := (f - bottom) * n / d
		b := &bs[idx]
		if b[0] == 0 || f < b[0] {
			b[0] = f
		}
		if b[1] == 0 || f > b[1] {
			b[1] = f
		}
	}

	process(bottom)
	process(top)
	for _, f := range special {
		process(f)
	}

	fmt.Println(fmt.Sprint(bs))

	pm := bs[0][1]
	mx := 0
	for _, b := range bs[1:] {
		if b[1] == 0 {
			continue
		}

		diff := b[0] - pm - 1
		if diff > mx {
			mx = diff
		}
		pm = b[1]
	}

	return mx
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
		{Input{2, 9, []int{4, 6}}, 3},
		{Input{6, 8, []int{7, 6, 8}}, 0},
		{Input{3, 15, []int{7, 9, 13}}, 4},
		{Input{10, 30, []int{19, 10, 15}}, 11},
	}

	for i, t := range tests {
		test(i, t.input, t.want)
	}
}
