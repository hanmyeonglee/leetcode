//go:build ignore

package main

import (
	"fmt"
	"leetcode/ds"
	"reflect"
)

type TreeNode = ds.TreeNode[int]

const (
	colorReset = "\033[0m"
	colorRed   = "\033[31m"
	colorGreen = "\033[32m"
)

type (
	Input  = *TreeNode
	Output = int
)

func recursion(node *TreeNode, gp, p bool) int {
	isEven := node.Val%2 == 0
	sm := 0
	if gp {
		sm += node.Val
	}

	if node.Left != nil {
		sm += recursion(node.Left, p, isEven)
	}
	if node.Right != nil {
		sm += recursion(node.Right, p, isEven)
	}

	return sm
}

func solution(input Input) Output {
	root := input
	return recursion(root, false, false)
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
		{ds.NewTree[int](6, 7, 8, 2, 7, 1, 3, 9, nil, 1, 4, nil, nil, nil, 5), 18},
		{ds.NewTree[int](1), 0},
	}

	for i, t := range tests {
		test(i, t.input, t.want)
	}
}
