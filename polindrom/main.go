package main

import (
	"bufio"
	"fmt"
	"os"
	"unicode"
)

func main() {
	var you string
	// Ввод строки через STDIN
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	var runes []rune
	for _, r := range input {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			runes = append(runes, unicode.ToLower(r))
		}
	}

	n := len(runes)
	isPal := true
	for i := 0; i < n/2; i++ {
		if runes[i] != runes[n-1-i] {
			isPal = false
			break
		}
	}
	if isPal {
		you = "true"
	} else {
		you = "false"
	}

	// Вывод результата
	fmt.Println(you)
}
