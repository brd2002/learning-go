package main

import (
	"fmt"
	"sync"
)

func task(id int, wg *sync.WaitGroup) {
	fmt.Println("doing task", id)
	defer wg.Done()
}
func main() {
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go task(i, &wg)
	}
	wg.Wait()
}
