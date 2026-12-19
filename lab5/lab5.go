package main

import (
	"fmt"
	"math"
	"sync"
)

type Point struct {
	X float64
	Y float64
}

type Robot struct {
	ID        int
	Pos       Point
	Neighbors []int
	Inbox     chan Point
}

func dist(a, b Point) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return math.Sqrt(dx*dx + dy*dy)
}

func compressRobots(robots []*Robot, eps float64) []*Robot {
	active := []*Robot{}
	for _, r := range robots {
		duplicate := false
		for _, a := range active {
			if dist(r.Pos, a.Pos) < eps {
				duplicate = true
				break
			}
		}
		if !duplicate {
			active = append(active, r)
		}
	}
	return active
}

func main() {
	var n int
	fmt.Scan(&n)

	robots := make([]*Robot, n)
	for i := 0; i < n; i++ {
		var x, y float64
		fmt.Scan(&x, &y)
		robots[i] = &Robot{
			ID:  i,
			Pos: Point{X: x, Y: y},
		}
	}

	const (
		radius  = 16.0
		eps     = 1e-4
		maxIter = 1000
	)

	iter := 0
	for iter < maxIter {
		robots = compressRobots(robots, eps)
		if len(robots) <= 1 {
			break
		}

		m := len(robots)
		for i := 0; i < m; i++ {
			robots[i].Neighbors = []int{}
			robots[i].Inbox = make(chan Point, m)
		}

		for i := 0; i < m; i++ {
			for j := i + 1; j < m; j++ {
				if dist(robots[i].Pos, robots[j].Pos) <= radius {
					robots[i].Neighbors = append(robots[i].Neighbors, j)
					robots[j].Neighbors = append(robots[j].Neighbors, i)
				}
			}
		}

		wg := sync.WaitGroup{}

		for i := 0; i < m; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				for _, nb := range robots[idx].Neighbors {
					robots[nb].Inbox <- robots[idx].Pos
				}
			}(i)
		}
		wg.Wait()

		newPositions := make([]Point, m)
		for i := 0; i < m; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				r := robots[idx]
				sumX := r.Pos.X
				sumY := r.Pos.Y

				for j := 0; j < len(r.Neighbors); j++ {
					p := <-r.Inbox
					sumX += p.X
					sumY += p.Y
				}

				count := float64(1 + len(r.Neighbors))
				newPositions[idx] = Point{
					X: sumX / count,
					Y: sumY / count,
				}
			}(i)
		}
		wg.Wait()

		for i := 0; i < m; i++ {
			robots[i].Pos = newPositions[i]
		}

		iter++
	}

	if len(robots) == 1 {
		fmt.Printf("Rendezvous atins în %d iterații la punctul (%.4f, %.4f)\n", iter, robots[0].Pos.X, robots[0].Pos.Y)
	} else {
		fmt.Printf("Oprit după %d iterații cu %d clustere rămase:\n", iter, len(robots))
		for i, r := range robots {
			fmt.Printf("Cluster %d: (%.4f, %.4f)\n", i+1, r.Pos.X, r.Pos.Y)
		}
	}
}
