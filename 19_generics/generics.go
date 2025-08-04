package main

import (
	"fmt"
	"time"
)

func printSlice [T any] (items []T) {
	for _, item := range items {
		fmt.Println(item)
	}
} 
func task(id int){
	fmt.Println("Task", id, "started")
	// fmt.Println("Task", id, "completed")
}

func main() {
	// names := []string{"Alice", "Bob", "Charlie"}
	// printSlice(names)
	for i := 0  ; i < 10 ; i++{
		go task(i)
	}
	time.Sleep(time.Second * 3)
}
