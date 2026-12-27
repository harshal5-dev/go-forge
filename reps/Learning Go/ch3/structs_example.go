package main

import "fmt"

func structsExample() {
	type Person struct {
		name string
		age  int
		pet  string
	}

	var fred Person
	bob := Person{}
	julia := Person{
		"Julia",
		40,
		"Cat",
	}
	beth := Person{
		age:  30,
		name: "Beth",
	}
	bob.name = "Bob"
	var person struct {
		name string
		age  int
		pet  string
	}
	person.name = "shraddha"
	person.age = 28
	person.pet = "loin"
	pet := struct {
		name string
		kind string
	}{
		name: "Fido",
		kind: "dog",
	}
	type firstPerson struct {
		name string
		age  int
	}
	f := firstPerson{
		name: "Bob",
		age:  50,
	}
	var g struct {
		name string
		age  int
	}
	g = f

	fmt.Println("fred =>", fred)
	fmt.Println("bob =>", bob)
	fmt.Println("julia =>", julia)
	fmt.Println("beth =>", beth)
	fmt.Println("person =>", person)
	fmt.Println("pet =>", pet)
	fmt.Println(f == g)
}
