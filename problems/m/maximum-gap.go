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
	n := len(nums)
	if n == 1 {
		return 0
	}

	mx, mn := nums[0], nums[0]
	for _, num := range nums {
		if num > mx {
			mx = num
		}
		if num < mn {
			mn = num
		}
	}

	if mx == mn {
		return 0
	}
	if mx-mn == 1 {
		return 1
	}

	buckets := make([][2]int, n)
	for i := 0; i < n; i++ {
		buckets[i][0] = 1000000001
		buckets[i][1] = -1
	}

	numerator := mx - mn + 1
	for _, num := range nums {
		idx := (num - mn) * n / numerator
		b := &buckets[idx]
		if num < b[0] {
			b[0] = num
		}
		if num > b[1] {
			b[1] = num
		}
	}

	prevMax := buckets[0][1]
	mxDiff := 0
	for _, bucket := range buckets[1:] {
		bucketMin, bucketMax := bucket[0], bucket[1]
		if bucketMax == -1 {
			continue
		}

		diff := bucketMin - prevMax
		if mxDiff < diff {
			mxDiff = diff
		}

		prevMax = bucketMax
	}

	return mxDiff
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
		{Input{3, 6, 9, 1}, 3},
		{Input{10}, 0},
		{Input{1, 1, 1, 1, 1, 5, 5, 5, 5, 5}, 4},
	}

	for i, t := range tests {
		test(i, t.input, t.want)
	}
}
