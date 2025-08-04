package main

import (
	"fmt"
	"os"
)
func main(){
	// f , err := os.Open("example.txt")
	// if err != nil {
	// 	panic(err)
	// }
	// fileInfo , err  := f.Stat()
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(fileInfo.Name())
	// fmt.Println(fileInfo.IsDir())
	// // read file content
	// f1 , err :=  os.Open("example.txt")
	// if err != nil {
	// 	panic(err)
	// }
	// buf := make([]byte, fileInfo.Size())
	// d , err := f1.Read(buf)
	// if (err != nil) {
	// 	panic(err)
	// }
	// fmt.Println(d , string(buf))
	// defer f1.Close()
	// defer f.Close()
	
	// simple and easy way to read file content
	f , err := os.ReadFile("example.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(f))
}