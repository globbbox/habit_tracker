package habit

import (
	"errors"
	"habit_tracker/internal/domain/entities"
)

type DumbStorage struct {
	habits []entities.Habit
}

func NewDumbStorage() *DumbStorage {
	return &DumbStorage{habits: []entities.Habit{}}
}

func (s *DumbStorage) GetByID(id int) (entities.Habit, error) {
	for _, habit := range s.habits {
		if habit.Id == id {
			return habit, nil
		}
	}
	return entities.Habit{}, errors.New("Habit not found")
}

func (s *DumbStorage) GetAll() ([]entities.Habit, error) {
	return s.habits, nil
}

func (s *DumbStorage) Save(habits []entities.Habit) error {
	s.habits = append(s.habits, habits...)
	return nil
}

func (s *DumbStorage) Update(id int, habit entities.Habit) error {
	s.habits[id] = habit
	return nil
}

func (s *DumbStorage) Delete(id int) error {
	s.habits = append(s.habits[:id], s.habits[id+1:]...)
	return nil
}
