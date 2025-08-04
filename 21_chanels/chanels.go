package main

import (
	"fmt"
	"math/rand"
	"time"
)

// sending data to channel
func processChan(numChan chan int) {
	for num := range numChan {
		fmt.Println("Processing channel...", num)
		time.Sleep(time.Second * 2)
	}
}

func main() {
	numChan := make(chan int)
	go processChan(numChan)
	// numChan <- 42
	for {
		numChan <- rand.Intn(100)
	}
	time.Sleep(time.Second * 2)
	// messageChan := make(chan string)
	// messageChan <- "ping" // blocking
	// msg := <-messageChan
	// fmt.Println(msg)
}
