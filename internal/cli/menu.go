package cli

import (
	"fmt"
)

type Menu struct {
	app  App
	Exit bool
}

func NewMenu(app App) *Menu {
	menu := Menu{app: app}
	menu.Exit = false
	return &menu
}

func (m *Menu) PrintMenu() {
	fmt.Println("\nТрекер привычек:")
	fmt.Println("1. Создать привычку")
	fmt.Println("2. Список привычек")
	fmt.Println("3. Отметить выполнение")
	fmt.Println("4. История привычки")
	fmt.Println("0. Выход")
}

func (m *Menu) HandleChoice(choice int) error {
	switch choice {
	case 1:
		return m.app.SetNewHabit()
	case 2:
		return m.app.ShowAllHabits()
	case 3:
		return m.app.SetNewLogToHabit()
	case 4:
		return m.app.ShowAllLogByHabits()
	case 0:
		m.Exit = true
		return nil
	default:
		return fmt.Errorf("неизвестный выбор: %d", choice)
	}
}
