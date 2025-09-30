package main

import (
	"fmt"
	"sort"
)

func main() {
	// Ввод координат точки p
	var px, py int
	fmt.Scan(&px, &py)

	// Ввод количества точек
	var n int
	fmt.Scan(&n)

	type point struct{ x, y int }
	var minDist = -1
	var closest []point

	for i := 0; i < n; i++ {
		var x, y int
		fmt.Scan(&x, &y)
		d := (px-x)*(px-x) + (py-y)*(py-y)
		if minDist == -1 || d < minDist {
			minDist = d
			closest = []point{{x, y}}
		} else if d == minDist {
			closest = append(closest, point{x, y})
		}
	}

	sort.Slice(closest, func(i, j int) bool {
		if closest[i].x == closest[j].x {
			return closest[i].y < closest[j].y
		}
		return closest[i].x < closest[j].x
	})

	// Вывод результата
	for _, p := range closest {
		fmt.Printf("%d %d\n", p.x, p.y)
	}
}
