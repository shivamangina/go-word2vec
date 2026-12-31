package main

import (
	"errors"
	"fmt"
)

// vector and dot products
// cosine simimarity
// Sigmoid
// Log loss

func DotProduct(a []int, b []int) (res int, error error) {
	if len(a) != len(b) {
		return 0, errors.New("vectors must be the same length")
	}

	for i := range a {
		res += a[i] * b[i]
	}

	return

}

func CrossProduct(a []int, b []int) (res []int, error error) {

}

func main() {
	a := []int{1, 2, 3}
	b := []int{4, 5, 6}
	res, err := DotProduct(a, b)
	fmt.Println(res, err)

}
