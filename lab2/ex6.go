package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)
		ch1 <- "Robot 1"
	}()

	go func() {
		time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)
		ch2 <- "Robot 2"
	}()

	select {
	case castigator := <-ch1:
		fmt.Printf("%s a ajuns primul la finish!\n", castigator)
	case castigator := <-ch2:
		fmt.Printf("%s a ajuns primul la finish!\n", castigator)
	}
}
