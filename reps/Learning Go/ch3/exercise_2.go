package main

import "fmt"

func exercise2() {
	message := "Hi 👩 and 👨"
	runes := []rune(message)
	fmt.Println("runes[3]  => ", string(runes[3]))
}
