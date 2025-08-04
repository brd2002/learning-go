package main

import (
	"fmt"
)
// const , var declear possible but
// but short hand notation not possible
// const name string = "anu ruidas"
func main() {
	const name = "bharat ruidas"
	// constant grouping 
	const (
		port = 8080
		host = "localhost"
	)
	fmt.Println(port)
	fmt.Println(host)
}