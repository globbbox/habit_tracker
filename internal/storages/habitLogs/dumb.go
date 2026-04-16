package habitLogs

import (
	"errors"
	"habit_tracker/internal/domain/entities"
	"time"
)

type DumbStorage struct {
	habitsLogs []entities.HabitLogs
}

func NewDumbStorage() *DumbStorage {
	return &DumbStorage{}
}

func (m DumbStorage) GetByHabitID(id int) ([]entities.HabitLogs, error) {
	var result []entities.HabitLogs

	for _, log := range m.habitsLogs {
		if id == log.IdHabit {
			result = append(result, log)
		}
	}
	return result, nil
}

func (m DumbStorage) GetAll() ([]entities.HabitLogs, error) {
	return m.habitsLogs, nil
}

func (m DumbStorage) Save(habitLogs []entities.HabitLogs) error {
	m.habitsLogs = append(m.habitsLogs, habitLogs...)
	return nil
}

func (m DumbStorage) UpdateByHabitID(id int, habitLogs []entities.HabitLogs) error {
	m.DeleteByHabitID(id)
	return m.Save(habitLogs)
}

func (m DumbStorage) DeleteByHabitID(id int) error {
	for i, log := range m.habitsLogs {
		if id == log.IdHabit {
			m.habitsLogs = append(m.habitsLogs[:i], m.habitsLogs[i+1:]...)
		}
	}

	return nil
}

func (m DumbStorage) GetByHabitIDAndDate(id int, targetDate time.Time) (entities.HabitLogs, error) {
	checkDate := targetDate.Truncate(24 * time.Hour)

	for _, log := range m.habitsLogs {
		if id == log.IdHabit && log.Date.Truncate(24*time.Hour).Equal(checkDate) {
			return log, nil
		}
	}

	return entities.HabitLogs{}, errors.New("Не найдено")
}
