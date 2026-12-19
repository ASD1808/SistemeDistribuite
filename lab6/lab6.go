package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type Info struct {
	ID    int
	Value int
}

type Memory map[Info]struct{}

type Node struct {
	ID        int
	Neighbors []int
	M         Memory
	Crashed   bool
	Inbox     chan Memory
}

func diametru(adj [][]int) int {
	n := len(adj)
	diam := 0
	for src := 0; src < n; src++ {
		dist := make([]int, n)
		for i := range dist {
			dist[i] = -1
		}
		dist[src] = 0
		queue := []int{src}

		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]
			for _, v := range adj[u] {
				if dist[v] == -1 {
					dist[v] = dist[u] + 1
					queue = append(queue, v)
				}
			}
		}

		for _, d := range dist {
			if d == -1 {
				return -1
			}
			if d > diam {
				diam = d
			}
		}
	}
	return diam
}

func copyMemory(src Memory) Memory {
	dst := make(Memory, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func parseInts(line string) []int {
	fields := strings.Fields(line)
	res := make([]int, 0, len(fields))
	for _, f := range fields {
		val, err := strconv.Atoi(f)
		if err == nil {
			res = append(res, val)
		}
	}
	return res
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	firstLine := parseInts(scanner.Text())
	if len(firstLine) < 2 {
		fmt.Println("Input invalid.")
		return
	}
	n, s := firstLine[0], firstLine[1]

	scanner.Scan()
	tokens := parseInts(scanner.Text())

	adj := make([][]int, n)
	for i := 0; i < n; i++ {
		if scanner.Scan() {
			adj[i] = parseInts(scanner.Text())
		}
	}

	diam := diametru(adj)
	if diam == -1 {
		fmt.Println("Graful nu este tare conex.")
		return
	}

	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		mem := make(Memory)
		mem[Info{ID: i, Value: tokens[i]}] = struct{}{}
		nodes[i] = &Node{
			ID:        i,
			Neighbors: adj[i],
			M:         mem,
			Crashed:   false,
			Inbox:     make(chan Memory, n),
		}
	}

	crashedCount := 0
	t := 0

	for {
		if crashedCount < s && rand.Intn(2) == 1 {
			alive := []int{}
			for i := 0; i < n; i++ {
				if !nodes[i].Crashed {
					alive = append(alive, i)
				}
			}
			if len(alive) > 0 {
				victim := alive[rand.Intn(len(alive))]
				nodes[victim].Crashed = true
				crashedCount++
			}
		}

		wg := sync.WaitGroup{}

		for i := 0; i < n; i++ {
			if nodes[i].Crashed {
				continue
			}
			wg.Add(1)
			go func(nd *Node) {
				defer wg.Done()
				snapshot := copyMemory(nd.M)
				for _, nb := range nd.Neighbors {
					if !nodes[nb].Crashed {
						nodes[nb].Inbox <- snapshot
					}
				}
			}(nodes[i])
		}
		wg.Wait()

		for i := 0; i < n; i++ {
			if nodes[i].Crashed {
				continue
			}
			wg.Add(1)
			go func(nd *Node) {
				defer wg.Done()
				for draining := true; draining; {
					select {
					case received := <-nd.Inbox:
						for info := range received {
							nd.M[info] = struct{}{}
						}
					default:
						draining = false
					}
				}
			}(nodes[i])
		}
		wg.Wait()

		if t > (s+1)*diam {
			break
		}

		t++
	}

	var finalMem []Info
	for _, nd := range nodes {
		if !nd.Crashed {
			for info := range nd.M {
				finalMem = append(finalMem, info)
			}
			break
		}
	}

	sort.Slice(finalMem, func(i, j int) bool {
		return finalMem[i].ID < finalMem[j].ID
	})

	fmt.Printf("Diametrul grafului: %d\n", diam)
	fmt.Printf("Iteratia de oprire: %d\n", t)
	for i, info := range finalMem {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("(%d, %d)", info.ID, info.Value)
	}
	fmt.Println()
}
