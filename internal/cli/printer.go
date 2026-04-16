package cli

import (
	"fmt"
	"habit_tracker/internal/domain/entities"
	"time"
)

type Printer struct{}

func NewPrinter() *Printer { return &Printer{} }

func (p *Printer) PrintHeader(header string) error {
	fmt.Printf("====%s====\n", header)
	return nil
}

func (p *Printer) PrintHabits(habits []entities.Habit) error {
	if len(habits) == 0 {
		fmt.Println("Нет Привычек")
		return nil
	}
	for i, habit := range habits {
		fmt.Printf("%d) %s \n", i+1, habit.Name)
	}
	return nil
}

func (p *Printer) PrintLogs(logs []entities.HabitLogs) error {
	if len(logs) == 0 {
		fmt.Println("Нет записей по привычке")
		return nil
	}
	for _, log := range logs {
		fmt.Printf("%s | %s \n", log.Date.Format(time.DateTime), log.Value)
	}

	return nil
}
