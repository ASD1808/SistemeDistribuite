package main

import (
	"fmt"
)

func floodingNode(id int, in <-chan int, out chan<- int, done chan<- int) {
	out <- id

	for receivedId := range in {
		if receivedId > id {
			out <- receivedId
		} else if receivedId == id {
			fmt.Printf("Nodul %d a detectat propriul ID și a devenit LIDER!\n", id)

			done <- id
			return
		}

	}
}

func main() {

	noduri := []int{12, 2, 24, 8, 15}
	n := len(noduri)

	canale := make([]chan int, n)
	for i := range canale {
		canale[i] = make(chan int, n)
	}

	done := make(chan int)

	fmt.Println("Încep alegerile în inelul unidirecțional...")

	for i := 0; i < n; i++ {
		canalIntrare := canale[i]

		canalIesire := canale[(i+1)%n]

		go floodingNode(noduri[i], canalIntrare, canalIesire, done)
	}

	lider := <-done
	fmt.Printf("Alegerile s-au încheiat cu succes. Liderul rețelei este nodul cu ID: %d.\n", lider)
}
