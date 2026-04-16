package main

import (
	"fmt"
	"habit_tracker/internal/cli"
	"habit_tracker/internal/repositories"
	"habit_tracker/internal/services"
	"habit_tracker/internal/storages/habit"
	"habit_tracker/internal/storages/habitLogs"
)

func main() {
	printer := cli.NewPrinter()
	prompter := cli.NewPrompter()
	habitStorage := habit.NewDumbStorage()
	habitLogsStorage := habitLogs.NewDumbStorage()

	repository := repositories.NewHabitRepository(
		habitStorage,
		habitLogsStorage,
	)
	habitService := services.NewHabitService(
		*repository,
	)

	app := cli.NewApp(*printer, *prompter, *habitService)
	menu := cli.NewMenu(*app)

	for menu.Exit != true {
		menu.PrintMenu()
		var choice int

		fmt.Scan(&choice)

		err := menu.HandleChoice(choice)
		if err != nil {
			fmt.Println(err)
			break
		}
	}
}
