package main

import (
	"fmt"
	"time"
)

func main() {
	// simple switch statement
	i := 3
	switch i {
	case 1:
		fmt.Println("True")
	case 2:
		fmt.Println("Two")
	case 3:
		fmt.Println("Three")
	default:
		fmt.Println("False")
	}
	// this is another time
	// multiple cases in one statement
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend!")
	default:
		fmt.Println("It's a weekday.")
	}
	// type switch
	whoAmI := func(i interface{}) {
		switch i.(type) {
		case int:
			fmt.Println("Integer")
		case string:
			fmt.Println("String")
		default:
			fmt.Println("Unknown")
		}
	}
	whoAmI(1)
	whoAmI("Hello")
	whoAmI(true)

}
