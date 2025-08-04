package main

import "fmt"

func main() {
	// age := 18
	// if age >= 18 {
	// 	fmt.Println("You are an adult.")
	// } else {
	// 	fmt.Println("You are a minor.")
	// }
	age := 58
	if age >= 18 && age <= 40 {
		fmt.Println("Person is an adult")
	}else if age > 40 {
		fmt.Println("Person is a middle-aged adult")
	}else {
		fmt.Println("Person is an old adult")
	}
	// another application of if else
	if age := 25; age >= 18 {
		fmt.Println("Person is an adult")
	}else {
		fmt.Println("Person is a minor")
	}
	// go does not have a ternary operator
	
	 
}
