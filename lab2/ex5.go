package main

import "fmt"

func main() {
	ch := make(chan string)

	go func() {
		ch <- "Mesaj de la send"
	}()

	receive := func(c <-chan string) string {
		return <-c
	}

	fmt.Println(receive(ch))
}
