package cli

import (
	"fmt"
)

type Prompter struct{}

func NewPrompter() *Prompter {
	return &Prompter{}
}

func (p *Prompter) GetHabit() (string, string, error) {
	var name string
	var typeHabit string

	fmt.Println("Введите название привычки и тип:")
	fmt.Scan(&name, &typeHabit)

	return name, typeHabit, nil
}

func (p *Prompter) GetHabitLog() (string, error) {
	var value string

	fmt.Println("Введите сегодняшнюю запись по привычке:")
	fmt.Scan(&value)

	return value, nil
}

func (p *Prompter) GetHabitName() (string, error) {
	var name string

	fmt.Println("Введите название привычки:")
	fmt.Scan(&name)

	return name, nil
}
