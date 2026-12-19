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
	Input  = [2][]int
	Output = int
)

func solution(input Input) Output {
	nums1, nums2 := input[0], input[1]
	n1, n2 := len(nums1), len(nums2)

	if 6*n1 < n2 || 6*n2 < n1 {
		return -1
	}

	sm1, sm2 := 0, 0
	for _, n := range nums1 {
		sm1 += n
	}
	for _, n := range nums2 {
		sm2 += n
	}

	if sm1 > sm2 {
		nums1, nums2 = nums2, nums1
		sm1, sm2 = sm2, sm1
		n1, n2 = n2, n1
	}

	var gain [6]int
	for _, n := range nums1 {
		gain[6-n]++
	}
	for _, n := range nums2 {
		gain[n-1]++
	}

	d := sm1 - sm2
	if d < 0 {
		d = -d
	}

	cnt := 0
	for p := 5; p >= 1 && d > 0; p-- {
		c := min(gain[p], (d+p-1)/p)
		d -= c * p
		cnt += c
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
		{Input{[]int{1, 2, 3, 4, 5, 6}, []int{1, 1, 2, 2, 2, 2}}, 3},
		{Input{[]int{1, 1, 1, 1, 1, 1, 1}, []int{6}}, -1},
		{Input{[]int{6, 6}, []int{1}}, 3},
		{Input{[]int{5, 6, 4, 3, 1, 2}, []int{6, 3, 3, 1, 4, 5, 3, 4, 1, 3, 4}}, 4},
		{Input{[]int{3, 3, 2, 4, 2, 6, 2}, []int{6, 2, 6, 6, 1, 1, 4, 6, 4, 6, 2, 5, 4, 2, 1}}, 8},
	}

	for i, t := range tests {
		test(i, t.input, t.want)
	}
}
