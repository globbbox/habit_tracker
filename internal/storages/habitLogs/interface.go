package habitLogs

import (
	"habit_tracker/internal/domain/entities"
	"time"
)

type Storage interface {
	GetByHabitID(id int) ([]entities.HabitLogs, error)
	GetByHabitIDAndDate(id int, date time.Time) (entities.HabitLogs, error)
	GetAll() ([]entities.HabitLogs, error)
	Save(habitLogs []entities.HabitLogs) error
	UpdateByHabitID(id int, habitLogs []entities.HabitLogs) error
	DeleteByHabitID(id int) error
}
