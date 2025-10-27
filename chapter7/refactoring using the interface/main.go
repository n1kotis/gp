package main

import (
	"fmt"
)

type Speaker interface {
	Speak() string
}

func saySomething(say ...Speaker) {
	for _, s := range say {
		fmt.Println(s.Speak())
	}
}

type cat struct{}

func (c cat) Speak() string {
	return "Purr meow"
}

type dog struct{}

func (d dog) Speak() string {
	return "Woof woof"
}

type person struct {
	name string
}

func (p person) Speak() string {
	return "Hi my name is " + p.name + "."
}

func main() {
	c := cat{}
	d := dog{}
	p := person{name: "Billy"}
	saySomething(c, d, p)
}
