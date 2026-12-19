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
	primaryID := 0

	for msg := range inboxes[id] {
		switch msg.Type {
		case "R1":
			msg.ReplyCh <- localX

		case "W1":
			if primaryID != id {
				inboxes[primaryID] <- Message{Type: "W2_REQ", SenderID: id}
				resp := <-inboxes[id]
				localX = resp.Value
				primaryID = id

				for j := 0; j < n; j++ {
					if j != id {
						inboxes[j] <- Message{Type: "SET_PRIMARY", SenderID: id, Value: id}
					}
				}
				for ack := 0; ack < n-1; ack++ {
					<-inboxes[id]
				}
			}

			localX = msg.Value
			msg.ReplyCh <- 1

		case "W2_REQ":
			primaryID = msg.SenderID
			inboxes[msg.SenderID] <- Message{Type: "W2_RESP", SenderID: id, Value: localX}

		case "SET_PRIMARY":
			primaryID = msg.Value
			inboxes[msg.SenderID] <- Message{Type: "ACK_PRIMARY", SenderID: id}

		case "SYNC":

			for j := 0; j < n; j++ {
				if j != id {
					inboxes[j] <- Message{Type: "W4", SenderID: id, Value: localX}
				}
			}

			for ack := 0; ack < n-1; ack++ {
				<-inboxes[id]
			}
			msg.ReplyCh <- 1

		case "W4":
			localX = msg.Value
			inboxes[msg.SenderID] <- Message{Type: "W5", SenderID: id}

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

	currentPrimary := 0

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
			currentPrimary = id
		} else if op == "SYNC" {
			reply := make(chan int)
			inboxes[currentPrimary] <- Message{Type: "SYNC", ReplyCh: reply}
			<-reply
		}
	}

	for i := 0; i < n; i++ {
		inboxes[i] <- Message{Type: "STOP"}
	}
	wg.Wait()
}
