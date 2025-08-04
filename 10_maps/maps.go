package main

import "fmt"

func main() {
	// creating map
	m := make(map[string]string)
	// setting element
	m["name"] = "John"
	m["age"] = "30"
	// IMP : if key does not exist, it returns the zero value for the type of the value
	// fmt.Println(m["anu"])
	fmt.Println(len(m))
	delete(m, "name")
	fmt.Println(m)
}
