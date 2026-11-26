package main

import "fmt"

func main() {
	ch := make(chan string)

	go func() {
		ch <- "Primul mesaj"
		ch <- "Al doilea mesaj"
	}()

	fmt.Println(<-ch)
	fmt.Println(<-ch)
}
