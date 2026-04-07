package repositories

import "habit_tracker/internal/interfaces"

type HabitRepository struct {
	storage interfaces.HabitStorage
}

func NewHabitRepository(storage interfaces.HabitStorage) *HabitRepository {
	return &HabitRepository{storage: storage}
}

func (repository *HabitRepository) GetHabit(id int) (*interfaces.Habit, error) {
	return repository.storage.GetHabitByID(id)
}

func (repository *HabitRepository) SaveHabits(habit *interfaces.Habit) {
	repository.storage.SaveHabit(habit)
}

func (repository *HabitRepository) UpdateHabit(id int, habit *interfaces.Habit) error {
	return repository.storage.UpdateHabit(id, habit)
}

func (repository *HabitRepository) DeleteHabits(id int) error {
	return repository.storage.DeleteHabit(id)
}
