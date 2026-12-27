package main

import "fmt"

type Employee struct {
	firstName string
	lastName  string
	id        int
}

func exercise3() {

	firstEmp := Employee{"Harshal", "Ganbote", 1234}
	secondEmp := Employee{
		firstName: "Shraddha",
		lastName:  "Ganbote",
		id:        1235,
	}
	var thirdEmp Employee
	thirdEmp.firstName = "Jhon"
	thirdEmp.lastName = "Wick"
	thirdEmp.id = 1236

	fmt.Println("firstEmp =>", firstEmp)
	fmt.Println("secondEmp =>", secondEmp)
	fmt.Println("thirdEmp =>", thirdEmp)
}
