package main

import (
	"fmt"
	"sync"
)

func main() {
	ch := make(chan string)
	wg := sync.WaitGroup{}

	wg.Add(1)
	go func() {
		defer wg.Done()
		mesaj := <-ch
		fmt.Println("Primit în goroutină:", mesaj)
	}()

	ch <- "salut"
	wg.Wait()
}
