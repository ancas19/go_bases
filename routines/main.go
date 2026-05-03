package main

import (
	"fmt"
	"time"
)

func main() {
	go myProcess("pA")
	go myProcess("pB")

	time.Sleep(10 * time.Second)

	myFirstChannel := make(chan string)
	go myProcessWithChannel("C", myFirstChannel)
	result := <-myFirstChannel
	fmt.Println(result)
	close(myFirstChannel)

	channelA := make(chan string)
	channelB := make(chan string)

	go myProcessWithChannel("pD", channelA)
	go myOtherProcessWithChannel("pE", channelB)

	resultA := <-channelA
	fmt.Println(resultA)
	close(channelA)

	resultB := <-channelB
	fmt.Println(resultB)
	close(channelB)
}

func myProcessWithChannel(p string, c chan string) {
	i := 0
	for i < 15 {
		fmt.Printf("Process %s - num %d\n", p, i)
		time.Sleep(150 * time.Millisecond)
		i++
	}
	c <- "OK"
}

func myProcess(p string) {
	i := 0
	for i < 15 {
		fmt.Printf("Process %s - num %d\n", p, i)
		time.Sleep(150 * time.Millisecond)
		i++
	}
}

func myOtherProcessWithChannel(p string, c chan string) {
	i := 0
	for i < 20 {
		fmt.Printf("Process %s - num %d\n", p, i)
		time.Sleep(150 * time.Millisecond)
		i++
	}
	c <- "OK 2"
}
