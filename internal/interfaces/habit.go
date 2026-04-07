package interfaces

type Habit struct {
	name      string
	typeHabit string
}

type HabitStorage interface {
	GetHabitByID(id int) (*Habit, error)
	GetAllHabits() ([]Habit, error)
	SaveHabit(habit *Habit) error
	UpdateHabit(id int, habit *Habit) error
	DeleteHabit(id int) error
}
