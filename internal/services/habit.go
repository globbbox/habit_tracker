package services

import (
	"errors"
	"habit_tracker/internal/domain/entities"
	"habit_tracker/internal/repositories"
	"time"
)

type HabitService struct {
	repository repositories.HabitRepository
}

func NewHabitService(
	repository repositories.HabitRepository,
) *HabitService {
	return &HabitService{repository: repository}
}

func (s *HabitService) SetNewHabit(name string, typeHabit string) error {
	var newHabitId int

	allHabits, _ := s.repository.GetAllHabits()

	if len(allHabits) > 0 {
		newHabitId = len(allHabits) - 1
	} else {
		newHabitId = 0
	}

	habits := []entities.Habit{}
	habits = append(habits, entities.Habit{Id: newHabitId, Name: name, TypeHabit: typeHabit})

	return s.repository.SaveHabits(habits)
}

func (s *HabitService) GetAllHabits() ([]entities.Habit, error) {
	habits, err := s.repository.GetAllHabits()
	if err != nil {
		return nil, err
	}

	return habits, nil
}

func (s *HabitService) SetNewLogToHabit(habitName string, logValue string) error {
	habits, err := s.repository.GetAllHabits()
	var neededHabit entities.Habit
	var newLogId int
	dateNow := time.Now()

	if err != nil {
		return err
	}
	for _, habit := range habits {
		if habit.Name == habitName {
			neededHabit = habit
		}
	}
	if neededHabit.Name == "" {
		return errors.New("Привычка " + habitName + " не существует")
	}

	allLogs, _ := s.repository.GetAllHabitsLogs()

	if len(allLogs) > 0 {
		newLogId = len(allLogs) - 1
	} else {
		newLogId = 0
	}

	logs := []entities.HabitLogs{}
	logs = append(
		logs,
		entities.HabitLogs{
			Id:      newLogId,
			IdHabit: neededHabit.Id,
			Value:   logValue,
			Date:    dateNow,
		},
	)

	seartchLog, err := s.repository.GetLog(newLogId, dateNow)

	if err == errors.New("Не найдено") && seartchLog.Id == 0 {
		return errors.New("Лог за сегодня уже существует")
	}

	s.repository.SaveLog(logs)
	return nil
}

func (s *HabitService) GetAllLogByHabits(habitName string) ([]entities.HabitLogs, error) {
	habits, err := s.repository.GetAllHabits()
	if err != nil {
		return nil, err
	}
	var neededHabit entities.Habit

	for _, habit := range habits {
		if habit.Name == habitName {
			neededHabit = habit
		}
	}

	habitsLogs, err := s.repository.GetLogsByHabitId(neededHabit.Id)
	if err != nil {
		return nil, err
	}

	return habitsLogs, nil
}
