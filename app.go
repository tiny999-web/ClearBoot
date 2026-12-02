package main

import (
	"fmt"

	"ClearBoot/internal/scanner"
)

type App struct{}

func NewApp() *App {
	return &App{}
}

func (a *App) Scan(includeTasks bool) ([]scanner.StartupItem, error) {
	return scanner.ScanAll(includeTasks)
}

func (a *App) Toggle(id string, enabled bool) error {
	items, err := scanner.ScanAll(true)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.ID != id {
			continue
		}
		return scanner.SetEnabled(item, enabled)
	}
	return fmt.Errorf("startup item not found: %s", id)
}

func (a *App) IsAdmin() bool {
	return scanner.IsElevated()
}
