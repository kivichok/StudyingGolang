package main

import "fmt"

func main() {
	// Переменные для ввода
	var a, b, d int

	// Ввод диапазона и делителя
	fmt.Scan(&a, &b, &d)

	op := a
	a = b
	for ; a != op && a%d != 0; a-- {
	}
	if a == op {
		a = -1
	}

	// Вывод результата
	fmt.Printf("%d\n", a)
}
