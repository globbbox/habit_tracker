package memory

import "habit_tracker/internal/interfaces"

type MemoryHabitStorage struct {
	habits []interfaces.Habit
}

func NewMemoryHabitStorage() *MemoryHabitStorage {
	return &MemoryHabitStorage{habits: []interfaces.Habit{}}
}

func (memoryHabit *MemoryHabitStorage) GetHabitByID(id int) interfaces.Habit {
	return memoryHabit.habits[id]
}

func (memoryHabit *MemoryHabitStorage) GetAllHabits() []interfaces.Habit {
	return memoryHabit.habits
}

func (memoryHabit *MemoryHabitStorage) SaveHabit(habit interfaces.Habit) {
	memoryHabit.habits = append(memoryHabit.habits, habit)
}

func (memoryHabit *MemoryHabitStorage) UpdateHabit(id int, habit interfaces.Habit) error {
	memoryHabit.habits[id] = habit
	return nil
}

func (memoryHabit *MemoryHabitStorage) DeleteHabit(id int) error {
	memoryHabit.habits = append(memoryHabit.habits[:id], memoryHabit.habits[id+1:]...)
	return nil
}
