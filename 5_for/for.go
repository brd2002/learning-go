package main

// for --> only construct in go for looping
func main() {
	// for i := 0; i < 10; i++ {
	// 	fmt.Println(i)
	// }

	// this is memic of while loop
	i := 1
	for i <= 10 {
		// fmt.Println(i)
		i++
	}
	// infinite loop
	// for {
	// 	fmt.Println("infinite loop")
	// }
	// classic for loop
	for i := 0; i < 10; i++ {
		if i == 5 {
			break
		}
		// fmt.Println(i)
	}
	// this is not working
	// for i := range (3, 10) {
	// 	fmt.Println(i)
	// }
}
