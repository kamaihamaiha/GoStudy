package main

import "fmt"

type Animal struct {
	Name string
}

type Cat struct {
	Animal
	Color string
}

func main() {
	var anim = Animal{"cat"}
	cat := Cat{anim, "white"}
	fmt.Println(cat.Name, cat.Color)
}
