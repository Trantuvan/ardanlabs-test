package main

import (
	"fmt"
)

type speaker interface {
	Speak()
}

type Dog struct {
	Name       string
	IsMammal   bool
	PackFactor int
}

func (d *Dog) Speak() {
	fmt.Printf("My name is %s, it is, %t, I am a mammal, I am a mammal with a pack factor of %d\n",
		d.Name,
		d.IsMammal,
		d.PackFactor)
}

type Cat struct {
	Name        string
	IsMammal    bool
	ClimbFactor int
}

func (c *Cat) Speak() {
	fmt.Printf("My name is %s, it is, %t, I am a mammal, I am a mammal with a climb factor of %d\n",
		c.Name,
		c.IsMammal,
		c.ClimbFactor)
}

func main() {
	animals := []speaker{
		&Dog{"Fochi", true, 1},
		&Cat{"Milo", true, 4},
	}

	for i := range animals {
		animals[i].Speak()
	}
}
