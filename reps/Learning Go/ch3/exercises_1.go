package main

import "fmt"

func exercise1() {
	greetings := []string{"Hello", "Hola", "नमस्कार", "こんにちは", "Привіт"}
	greetingsSlice1 := greetings[:2]
	greetingsSlice2 := greetings[1:4]
	greetingsSlice3 := greetings[3:]

	fmt.Println("greetings =>", greetings)
	fmt.Println("greetingsSlice1 =>", greetingsSlice1)
	fmt.Println("greetingsSlice2 =>", greetingsSlice2)
	fmt.Println("greetingsSlice3 =>", greetingsSlice3)
}
