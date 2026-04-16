package cli

import (
	"habit_tracker/internal/domain/entities"
	"habit_tracker/internal/services"
)

type App struct {
	printer      Printer
	prompter     Prompter
	habitService services.HabitService
}

func NewApp(
	printer Printer,
	prompter Prompter,
	habitService services.HabitService,
) *App {
	return &App{
		printer:      printer,
		prompter:     prompter,
		habitService: habitService,
	}
}

func (s *App) SetNewHabit() error {
	name, typeHabit, _ := s.prompter.GetHabit()
	return s.habitService.SetNewHabit(name, typeHabit)
}

func (s *App) ShowAllHabits() error {
	s.printer.PrintHeader("Все ваши Привычки")
	habits, err := s.habitService.GetAllHabits()
	if err != nil {
		return err
	}
	err = s.printer.PrintHabits(habits)
	if err != nil {
		return err
	}
	return nil
}

func (s *App) SetNewLogToHabit() error {
	habitName, err := s.prompter.GetHabitName()
	if err != nil {
		return err
	}
	logValue, err := s.prompter.GetHabitLog()
	if err != nil {
		return err
	}
	err = s.habitService.SetNewLogToHabit(habitName, logValue)
	if err != nil {
		return err
	}
	return nil
}

func (s *App) ShowAllLogByHabits() error {
	habitName, err := s.prompter.GetHabitName()
	if err != nil {
		return err
	}
	var habitsLogs []entities.HabitLogs
	habitsLogs, err = s.habitService.GetAllLogByHabits(habitName)
	if err != nil {
		return err
	}
	s.printer.PrintHeader("Ваши записи по привычке")
	s.printer.PrintLogs(habitsLogs)

	return nil
}
