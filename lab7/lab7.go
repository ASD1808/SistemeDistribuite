package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Message struct {
	SenderID int
	Round    int
	Value    int
}

type Node struct {
	id          int
	x           int
	s           int
	n           int
	isByzantine bool
	inbox       chan Message
}

func (node *Node) BcastRound1(nodes []*Node) {
	for j := 0; j < node.n; j++ {
		valToSent := node.x
		if node.isByzantine {
			valToSent = rand.Intn(2)
		}
		nodes[j].inbox <- Message{SenderID: node.id, Round: 1, Value: valToSent}
	}
}

func (node *Node) BcastRound2(nodes []*Node, tieValue int) {
	for j := 0; j < node.n; j++ {
		if j == node.id {
			continue
		}
		valToSent := tieValue
		if node.isByzantine {
			valToSent = rand.Intn(2)
		}
		nodes[j].inbox <- Message{SenderID: node.id, Round: 2, Value: valToSent}
	}
}

func (node *Node) run(nodes []*Node, done chan<- int, globalWG *sync.WaitGroup) {
	defer globalWG.Done()

	for t := 0; t <= node.s+1; t++ {
		node.BcastRound1(nodes)

		count0 := 0
		count1 := 0
		received := 0
		for received < node.n {
			msg := <-node.inbox
			if msg.Round == 1 {
				if msg.Value == 0 {
					count0++
				} else {
					count1++
				}
				received++
			} else {
				node.inbox <- msg
				time.Sleep(10 * time.Millisecond)
			}
		}

		var majority, mult int
		if count1 >= (node.n/2)+1 {
			majority = 1
			mult = count1
		} else {
			majority = 0
			mult = count0
		}

		var tie int
		if node.id == t {
			node.BcastRound2(nodes, majority)
			tie = majority
		} else {
			for {
				msg := <-node.inbox
				if msg.Round == 2 && msg.SenderID == t {
					tie = msg.Value
					break
				} else {
					node.inbox <- msg
					time.Sleep(10 * time.Millisecond)
				}
			}
		}

		if mult > (node.n/2)+node.s {
			node.x = majority
		} else {
			node.x = tie
		}
	}

	done <- node.x
}

func main() {
	var n, s int
	fmt.Scan(&n, &s)

	v := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&v[i])
	}

	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		nodes[i] = &Node{
			id:    i,
			x:     v[i],
			s:     s,
			n:     n,
			inbox: make(chan Message, n*2),
		}
	}

	wg := sync.WaitGroup{}
	done := make(chan int, n)

	for i := 0; i < n; i++ {
		wg.Add(1)

		if i < s {
			nodes[i].isByzantine = true
		} else {
			nodes[i].isByzantine = false
		}

		go nodes[i].run(nodes, done, &wg)
	}

	wg.Wait()

	valoareConsens := <-done

	fmt.Printf("%d\n", valoareConsens)
}
