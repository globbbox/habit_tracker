package entities

import "time"

type (
	Habit struct {
		Id        int
		Name      string
		TypeHabit string
	}

	HabitLogs struct {
		Id      int
		IdHabit int
		Value   string
		Date    time.Time
	}
)

func MakeHabit(name string, typeHabit string) Habit {
	return Habit{
		Name:      name,
		TypeHabit: typeHabit,
	}
}
