package main

import "fmt"
// copy value
// func changeName(num int){
// 	num = 10
// 	fmt.Println(num)
// }
// 
// by reference
func changeNum(num *int){
	*num = 10
	fmt.Println(num)
}
func main() {
	num := 5
	// changeName(num)
	fmt.Println(num)
	changeNum(&num)
	fmt.Println(num)
}
