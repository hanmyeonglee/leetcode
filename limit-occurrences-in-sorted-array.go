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
		nums []int
		k    int
	}
	Output = []int
)

func solution(input Input) Output {
	nums, k := input.nums, input.k
	n := len(nums)
	if len(nums) < k {
		return nums
	}

	r, w := 0, 0
	for r < n {
		v := nums[r]
		cnt := 0
		for r < n && v == nums[r] {
			r++
			cnt++
		}

		t := min(k, cnt) + w
		for w < t {
			nums[w] = v
			w++
		}
	}

	return nums[:w]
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
		{Input{[]int{1, 1, 1, 2, 2, 3}, 2}, Output{1, 1, 2, 2, 3}},
		{Input{[]int{1, 2, 3}, 1}, Output{1, 2, 3}},
	}

	for i, t := range tests {
		test(i, t.input, t.want)
	}
}
