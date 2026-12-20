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
	Output = int
)

func solution(input Input) Output {
	nums := input
	cnt := 0
	for len(nums) > 1 {
		isSorted := true
		mn, mnIdx := nums[0]+nums[1], 0
		for i := 0; i < len(nums)-1; i++ {
			sm := nums[i] + nums[i+1]
			if sm < mn {
				mn = sm
				mnIdx = i
			}

			if nums[i] > nums[i+1] {
				isSorted = false
			}
		}

		if isSorted {
			break
		}

		nums[mnIdx] = mn
		nums = append(nums[:mnIdx+1], nums[mnIdx+2:]...)
		cnt++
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
		{Input{5, 2, 3, 1}, 2},
		{Input{1, 2, 2}, 0},
		{Input{689, -360, 234, 673, 663, -741, 480, 860, -707, 209, 246, 792, 930, 696, -305}, 13},
	}

	for i, t := range tests {
		test(i, t.input, t.want)
	}
}
