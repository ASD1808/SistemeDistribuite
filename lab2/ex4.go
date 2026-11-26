package main

import "fmt"

func main() {
	done := make(chan bool)

	go func() {
		fmt.Println("Procesare în curs...")
		done <- true
	}()

	<-done
	fmt.Println("Procesarea s-a încheiat.")
}
