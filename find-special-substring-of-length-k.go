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
		s string
		k int
	}
	Output = bool
)

func solution(input Input) Output {
	s, k := input.s, input.k
	n := len(s)
	if n < k {
		return false
	}

	l, r := 0, 0
	for l < n && r < n {
		ch := s[l]
		for r-l < k && r < n && s[r] == ch {
			r++
		}
		if r-l == k {
			if r >= n || s[r] != ch {
				return true
			}
		}
		for r < n && s[r] == ch {
			r++
		}
		l = r
	}

	return false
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
		{Input{"aaabaaa", 3}, true},
		{Input{"abc", 2}, false},
		{Input{"jkjhfgg", 2}, true},
		{Input{"ccc", 2}, false},
		{Input{"ii", 1}, false},
	}

	for i, t := range tests {
		test(i, t.input, t.want)
	}
}
