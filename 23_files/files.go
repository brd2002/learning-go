package main

import (
	"bufio"
	"os"
)

func main() {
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

	// // simple and easy way to read file content
	// f , err := os.ReadFile("example.txt")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(string(f))
	// f, err := os.Create("example1.txt")
	// if err != nil {
	// 	panic(err)
	// }
	// f.WriteString("Hi go")
	// bytes := []byte("Hi go from bharat")
	// f.Write(bytes)
	// f.Close()
	sourceFile, err := os.Open("example.txt")
	if err != nil {
		panic(err)
	}
	defer sourceFile.Close()
	destFile, err := os.Create("example1.txt")
	if err != nil {
		panic(err)
	}
	defer destFile.Close()
	reader := bufio.NewReader(sourceFile)
	writer := bufio.NewWriter(destFile)
	for {
		b, err := reader.ReadByte()
		if err != nil {
			break
		}
		writer.WriteByte(b)
	}
	writer.Flush()
}
