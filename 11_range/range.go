package main

import "fmt"

func main() {
	nums := []int{1, 2, 3, 4, 5}
	total := 0
	// for i := 0; i < len(nums); i++ {
	// 	fmt.Println(nums[i])
	// 	total += nums[i]
	// }
	// fmt.Println("Total:", total)
	// first one is index , second one is value
	// for _ , num := range nums{
	// 	total += num
	// }
	// fmt.Println("Total:", total)
	for i, c := range nums {
		total += c
		fmt.Println("Index:", i, "Value:", c)
	}
	fmt.Println("Total:", total)
}
