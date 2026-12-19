package main

import (
	"fmt"
	"math/rand"
	"sync"
)

type Message struct {
	SenderID int
	Type     string
}

func node(id int, neighbors []int, initialState byte, inboxes []chan Message, cmdCh <-chan string, resCh chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	state := initialState

	for cmd := range cmdCh {
		switch cmd {
		case "PUSH":
			sent := 0
			if state == 'I' && len(neighbors) > 0 {
				target := neighbors[rand.Intn(len(neighbors))]
				inboxes[target] <- Message{SenderID: id, Type: "PUSH"}
				sent = 1
			}
			resCh <- sent
		case "UPDATE":
			for draining := true; draining; {
				select {
				case msg := <-inboxes[id]:
					if msg.Type == "PUSH" {
						state = 'I'
					}
				default:
					draining = false
				}
			}
			if state == 'I' {
				resCh <- 1
			} else {
				resCh <- 0
			}
		case "STOP":
			return
		}
	}
}

func main() {
	var n, m, s int
	fmt.Scan(&n, &m, &s)

	adj := make([][]int, n)
	for i := 0; i < m; i++ {
		var u, v int
		fmt.Scan(&u, &v)
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	inboxes := make([]chan Message, n)
	cmdChs := make([]chan string, n)
	resCh := make(chan int, n)

	for i := 0; i < n; i++ {
		inboxes[i] = make(chan Message, n+m)
		cmdChs[i] = make(chan string, 1)
	}

	wg := sync.WaitGroup{}
	for i := 0; i < n; i++ {
		initialState := byte('S')
		if i == s {
			initialState = 'I'
		}
		wg.Add(1)
		go node(i, adj[i], initialState, inboxes, cmdChs[i], resCh, &wg)
	}

	rounds := 0
	totalMessages := 0
	infectedCount := 1

	for infectedCount < n {
		rounds++

		for i := 0; i < n; i++ {
			cmdChs[i] <- "PUSH"
		}
		for i := 0; i < n; i++ {
			totalMessages += <-resCh
		}

		for i := 0; i < n; i++ {
			cmdChs[i] <- "UPDATE"
		}
		infectedCount = 0
		for i := 0; i < n; i++ {
			infectedCount += <-resCh
		}
	}

	for i := 0; i < n; i++ {
		cmdChs[i] <- "STOP"
	}
	wg.Wait()

	fmt.Println(rounds)
	fmt.Println(totalMessages)
}
