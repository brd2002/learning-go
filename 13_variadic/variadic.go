package main

import "fmt"
func sum(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}
func main() {
	// fmt.Println(a ...any)
	nums := []int{2,3,4,5}
	// result := sum(1, 2, 3, 4, 5)
	result := sum(nums...)
	fmt.Println(result)
}
