package main

import (
	"fmt"
	"sync"
)

type Message struct {
	Type     string
	SenderID int
	Value    int
	ReplyCh  chan int
}

func node(id int, n int, inboxes []chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	localX := 0

	for msg := range inboxes[id] {
		switch msg.Type {
		case "R1":
			msg.ReplyCh <- localX

		case "W1":
			if id == 0 {
				localX = msg.Value
				ackCh := make(chan int, n)
				for j := 1; j < n; j++ {
					inboxes[j] <- Message{Type: "W3", SenderID: 0, Value: localX, ReplyCh: ackCh}
				}
				for ack := 0; ack < n-1; ack++ {
					<-ackCh
				}
				msg.ReplyCh <- 1
			} else {
				doneCh := make(chan int)
				inboxes[0] <- Message{Type: "W2", SenderID: id, Value: msg.Value, ReplyCh: doneCh}
				<-doneCh
				localX = msg.Value
				msg.ReplyCh <- 1
			}

		case "W2":
			localX = msg.Value
			ackCh := make(chan int, n)
			expectedAcks := 0
			for j := 1; j < n; j++ {
				if j == msg.SenderID {
					continue
				}
				inboxes[j] <- Message{Type: "W3", SenderID: 0, Value: localX, ReplyCh: ackCh}
				expectedAcks++
			}
			for ack := 0; ack < expectedAcks; ack++ {
				<-ackCh
			}
			msg.ReplyCh <- 1

		case "W3":
			localX = msg.Value
			msg.ReplyCh <- 1

		case "STOP":
			return
		}
	}
}

func main() {
	var n, m int
	fmt.Scan(&n, &m)

	inboxes := make([]chan Message, n)
	for i := 0; i < n; i++ {
		inboxes[i] = make(chan Message, n+2)
	}

	wg := sync.WaitGroup{}
	for i := 0; i < n; i++ {
		wg.Add(1)
		go node(i, n, inboxes, &wg)
	}

	for i := 0; i < m; i++ {
		var op string
		fmt.Scan(&op)

		if op == "R" {
			var id int
			fmt.Scan(&id)
			reply := make(chan int)
			inboxes[id] <- Message{Type: "R1", ReplyCh: reply}
			val := <-reply
			fmt.Println(val)
		} else if op == "W" {
			var id, val int
			fmt.Scan(&id, &val)
			reply := make(chan int)
			inboxes[id] <- Message{Type: "W1", Value: val, ReplyCh: reply}
			<-reply
		}
	}

	for i := 0; i < n; i++ {
		inboxes[i] <- Message{Type: "STOP"}
	}
	wg.Wait()
}
