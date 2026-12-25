//go:build ignore

package main

import (
	"fmt"
	"math/rand"
)

const (
	colorReset = "\033[0m"
	colorRed   = "\033[31m"
	colorGreen = "\033[32m"
)

type (
	Input  = any
	Output = int
)

func rand7() int {
	return rand.Intn(7) + 1
}

func solution() Output {
	for {
		n := (rand7()-1)*7 + rand7()
		if n <= 40 {
			return (n-1)%10 + 1
		}

		n = (n-40-1)*7 + rand7()
		if n <= 60 {
			return (n-1)%10 + 1
		}

		n = (n-60-1)*7 + rand7()
		if n <= 20 {
			return (n-1)%10 + 1
		}
	}
}

func test(idx int) {
	n := 100000
	var counts [11]int
	outOfRange := 0
	for i := 0; i < n; i++ {
		got := solution()
		if got < 1 || got > 10 {
			outOfRange++
			continue
		}
		counts[got]++
	}

	ok := outOfRange == 0
	expected := float64(n) / 10.0
	for v := 1; v <= 10; v++ {
		diff := float64(counts[v]) - expected
		if diff < 0 {
			diff = -diff
		}
		if diff/expected > 0.05 {
			ok = false
		}
	}

	color := colorRed
	if ok {
		color = colorGreen
	}
	fmt.Printf("%s##### Test case %d (n=%d) #####\n", color, idx, n)
	if outOfRange > 0 {
		fmt.Printf("Out of range [1, 10]: %d\n", outOfRange)
	}
	for v := 1; v <= 10; v++ {
		fmt.Printf("%2d: %6d (%.2f%%)\n", v, counts[v], float64(counts[v])*100/float64(n))
	}
	fmt.Printf("%s\n", colorReset)
}

func main() {
	tests := []struct {
		input Input
		want  Output
	}{
		{Input(nil), 0},
	}

	for i := range tests {
		test(i)
	}
}
