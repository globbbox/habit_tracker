package habit

import "habit_tracker/internal/domain/entities"

type Storage interface {
	GetByID(id int) (entities.Habit, error)
	GetAll() ([]entities.Habit, error)
	Save(habit []entities.Habit) error
	Update(id int, habit entities.Habit) error
	Delete(id int) error
}
