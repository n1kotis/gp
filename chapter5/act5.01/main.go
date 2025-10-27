package main

import (
	"fmt"
)

type employee struct {
	id        int
	firstName string
	lastName  string
}

type developer struct {
	individual employee
	hourlyRate int
	workWeek   [7]int
}

type weekDay int

const (
	monday weekDay = iota
	tuesday
	wednesday
	thursday
	friday
	saturday
	sunday
)

func (dev *developer) LogHours(wday weekDay, hours int) {
	dev.workWeek[wday] = hours
}

func (dev *developer) HoursWorked() int {
	value := 0
	for _, hours := range dev.workWeek {
		value += hours
	}
	return value
}

func main() {
	dev := developer{
		individual: employee{
			id:        12345,
			firstName: "Goshao",
			lastName:  "Novikov",
		},
		hourlyRate: 5,
	}
	dev.LogHours(monday, 8)
	dev.LogHours(tuesday, 10)

	fmt.Println("Hours worked on Monday:", dev.workWeek[monday])
	fmt.Println("Hours worked on Tuesday:", dev.workWeek[tuesday])
	fmt.Println("Hours worked this week:", dev.HoursWorked())
}
