package main

import (
	"fmt"
)

/*
// Asynchoronous
Understanding the Go Routines
func main() {
	go someFunc("1")
	go someFunc("2")
	go someFunc("3")
	go someFunc("4")
	fmt.Println("Hi")
	time.Sleep(time.Second * 2)
}
*/

// Synchronous
func main() {
	myChannel := make(chan string)      // Channel created for communicating strings
	anotherChannel := make(chan string) // Another Channel created for communcating strings and implement select statement
	go func() {
		myChannel <- "Data" // writing data through child go routine
	}()

	go func() {
		anotherChannel <- "cow"
	}()

	select {
	case msgFromMyChannel := <-myChannel:
		fmt.Println(msgFromMyChannel)
	case msgFromAnotherChannel := <-anotherChannel:
		fmt.Println(msgFromAnotherChannel)
	}
}
