package repositories

import (
	"habit_tracker/internal/domain/entities"
	"habit_tracker/internal/storages/habit"
	"habit_tracker/internal/storages/habitLogs"
	"time"
)

type HabitRepository struct {
	habitStorage     habit.Storage
	habitLogsStorage habitLogs.Storage
}

func NewHabitRepository(habitStorage habit.Storage, habitLogsStorage habitLogs.Storage) *HabitRepository {
	return &HabitRepository{
		habitStorage:     habitStorage,
		habitLogsStorage: habitLogsStorage,
	}
}

func (r *HabitRepository) GetHabit(id int) (entities.Habit, error) {
	return r.habitStorage.GetByID(id)
}

func (r *HabitRepository) GetAllHabits() ([]entities.Habit, error) {
	return r.habitStorage.GetAll()
}

func (r *HabitRepository) SaveHabits(habits []entities.Habit) error {
	return r.habitStorage.Save(habits)
}

func (r *HabitRepository) UpdateHabit(id int, habit entities.Habit) error {
	return r.habitStorage.Update(id, habit)
}

func (r *HabitRepository) DeleteHabits(id int) error {
	return r.habitStorage.Delete(id)
}

func (r *HabitRepository) GetLogsByHabitId(id int) ([]entities.HabitLogs, error) {
	return r.habitLogsStorage.GetByHabitID(id)
}

func (r *HabitRepository) SaveLog(logs []entities.HabitLogs) error {
	return r.habitLogsStorage.Save(logs)
}

func (r *HabitRepository) GetAllHabitsLogs() ([]entities.HabitLogs, error) {
	return r.habitLogsStorage.GetAll()
}

func (r *HabitRepository) GetLog(id int, date time.Time) (entities.HabitLogs, error) {
	return r.habitLogsStorage.GetByHabitIDAndDate(id, date)
}
