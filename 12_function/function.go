package main

import "fmt"
func add(a int , b int) int{
	return a + b
}
func getLanguages ()(string , string , string){
	return "Go", "Python", "JavaScript"
}
func main() {
	// fmt.Println("Hello, World!")
	fmt.Print(getLanguages())
}
