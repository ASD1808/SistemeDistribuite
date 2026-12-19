package main

import (
	"fmt"
	"sync"
)

type OpType int

const (
	Noop OpType = iota
	Ins
	Del
)

type Operation struct {
	Type     OpType
	Pos      int
	Char     rune
	ClientID int
}

type Message struct {
	Type     string
	SenderID int
	Op       Operation
	ReplyCh  chan string
}

func IT(o1, o2 Operation) Operation {
	if o1.Type == Noop || o2.Type == Noop {
		return o1
	}

	if o1.Type == Ins && o2.Type == Ins {
		if o2.Pos < o1.Pos || (o2.Pos == o1.Pos && o2.ClientID < o1.ClientID) {
			o1.Pos++
		}
		return o1
	}

	if o1.Type == Ins && o2.Type == Del {
		if o2.Pos < o1.Pos {
			o1.Pos--
		}
		return o1
	}

	if o1.Type == Del && o2.Type == Ins {
		if o2.Pos <= o1.Pos {
			o1.Pos++
		}
		return o1
	}

	if o1.Type == Del && o2.Type == Del {
		if o2.Pos < o1.Pos {
			o1.Pos--
		} else if o2.Pos == o1.Pos {
			return Operation{Type: Noop}
		}
		return o1
	}

	return o1
}

func applyOp(doc []rune, op Operation) []rune {
	switch op.Type {
	case Ins:
		res := make([]rune, 0, len(doc)+1)
		res = append(res, doc[:op.Pos]...)
		res = append(res, op.Char)
		res = append(res, doc[op.Pos:]...)
		return res
	case Del:
		res := make([]rune, 0, len(doc)-1)
		res = append(res, doc[:op.Pos]...)
		res = append(res, doc[op.Pos+1:]...)
		return res
	default:
		return doc
	}
}

func server(n int, serverCh chan Message, clientChs []chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	var doc []rune

	for msg := range serverCh {
		switch msg.Type {
		case "CLIENT_OP":
			doc = applyOp(doc, msg.Op)
			ackCh := make(chan string, n)
			for i := 0; i < n; i++ {
				if i == msg.SenderID {
					continue
				}
				clientChs[i] <- Message{
					Type:     "SERVER_OP",
					SenderID: msg.SenderID,
					Op:       msg.Op,
					ReplyCh:  ackCh,
				}
			}
			for i := 0; i < n-1; i++ {
				<-ackCh
			}
			msg.ReplyCh <- ""
		case "STOP":
			return
		}
	}
}

func client(id int, in chan Message, serverCh chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	var doc []rune
	var buffer []Operation

	for msg := range in {
		switch msg.Type {
		case "LOCAL_OP":
			doc = applyOp(doc, msg.Op)
			buffer = append(buffer, msg.Op)
			msg.ReplyCh <- ""
		case "READ":
			msg.ReplyCh <- string(doc)
		case "SYNC":
			for _, op := range buffer {
				ackCh := make(chan string)
				serverCh <- Message{
					Type:     "CLIENT_OP",
					SenderID: id,
					Op:       op,
					ReplyCh:  ackCh,
				}
				<-ackCh
			}
			buffer = nil
			msg.ReplyCh <- ""
		case "SERVER_OP":
			s := msg.Op
			newBuffer := make([]Operation, 0, len(buffer))
			for _, l := range buffer {
				newBuffer = append(newBuffer, IT(l, s))
				s = IT(s, l)
			}
			buffer = newBuffer
			doc = applyOp(doc, s)
			msg.ReplyCh <- ""
		case "STOP":
			return
		}
	}
}

func main() {
	var n, m int
	fmt.Scan(&n, &m)

	serverCh := make(chan Message, n+2)
	clientChs := make([]chan Message, n)
	for i := 0; i < n; i++ {
		clientChs[i] = make(chan Message, n+2)
	}

	wg := sync.WaitGroup{}
	wg.Add(1)
	go server(n, serverCh, clientChs, &wg)

	for i := 0; i < n; i++ {
		wg.Add(1)
		go client(i, clientChs[i], serverCh, &wg)
	}

	for i := 0; i < m; i++ {
		var cmd string
		fmt.Scan(&cmd)

		switch cmd {
		case "INS":
			var id, pos int
			var charStr string
			fmt.Scan(&id, &pos, &charStr)
			ch := []rune(charStr)[0]
			reply := make(chan string)
			clientChs[id] <- Message{
				Type:    "LOCAL_OP",
				Op:      Operation{Type: Ins, Pos: pos, Char: ch, ClientID: id},
				ReplyCh: reply,
			}
			<-reply
		case "DEL":
			var id, pos int
			fmt.Scan(&id, &pos)
			reply := make(chan string)
			clientChs[id] <- Message{
				Type:    "LOCAL_OP",
				Op:      Operation{Type: Del, Pos: pos, ClientID: id},
				ReplyCh: reply,
			}
			<-reply
		case "READ":
			var id int
			fmt.Scan(&id)
			reply := make(chan string)
			clientChs[id] <- Message{
				Type:    "READ",
				ReplyCh: reply,
			}
			fmt.Printf("\"%s\"\n", <-reply)
		case "SYNC":
			for id := 0; id < n; id++ {
				reply := make(chan string)
				clientChs[id] <- Message{
					Type:    "SYNC",
					ReplyCh: reply,
				}
				<-reply
			}
		}
	}

	for i := 0; i < n; i++ {
		clientChs[i] <- Message{Type: "STOP"}
	}
	serverCh <- Message{Type: "STOP"}
	wg.Wait()
}
