package main

import (
	"fmt"
	"time"
)

func main() {
	// Ввод текущего времени и времени в пути из STDIN
	var currentTimeStr string
	var hours, minutes int

	fmt.Scan(&currentTimeStr)
	fmt.Scan(&hours, &minutes)

	// ваш код...
	layout := "15:04:05"
	startTime, err := time.Parse(layout, currentTimeStr)
	if err != nil {
		fmt.Println("Ошибка парсинга:", err)
		return
	}
	duration := time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute
	arrivalTime := startTime.Add(duration).Format("15:04")

	// Вывод результата в STDOUT
	fmt.Printf("%s\n", arrivalTime)
}
