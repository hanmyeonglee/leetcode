//go:build ignore

package main

import (
	"fmt"
	"reflect"
	"slices"
)

const (
	colorReset = "\033[0m"
	colorRed   = "\033[31m"
	colorGreen = "\033[32m"
)

type (
	Input  = []int
	Output = int64
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func solution(input Input) Output {
	nums := input
	n := len(nums)
	max := 0
	for i, num := range nums {
		if num >= max {
			max = num
			nums[i] = num
		} else {
			nums[i] = gcd(max, num)
		}
	}

	slices.Sort(nums)
	var sum int64 = 0
	for i, g1 := range nums[:n/2] {
		if g1 == 1 {
			sum++
		} else {
			g2 := nums[n-i-1]
			sum += int64(gcd(g1, g2))
		}
	}

	return sum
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
		{Input{2, 6, 4}, 2},
		{Input{3, 6, 2, 8}, 5},
	}

	for i, t := range tests {
		test(i, t.input, t.want)
	}
}
