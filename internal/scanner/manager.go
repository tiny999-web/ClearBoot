package scanner

import (
	"fmt"
	"strings"
)

// ScanAll gathers startup items from registry, startup folders and Task Scheduler.
func ScanAll(includeTasks bool) ([]StartupItem, error) {
	var all []StartupItem
	reg, err := ScanRegistry()
	if err != nil {
		return nil, err
	}
	all = append(all, reg...)

	files, err := ScanStartupFolders()
	if err != nil {
		return nil, err
	}
	all = append(all, files...)

	if includeTasks {
		tasks, err := ScanTaskScheduler()
		if err != nil {
			return nil, err
		}
		for _, t := range tasks {
			item := t.StartupItem
			item.Trigger = string(t.Trigger)
			item.LastRun = t.LastRun
			item.Author = t.Author
			all = append(all, item)
		}
	}
	return all, nil
}

// SetEnabled toggles an item by ID according to its source.
func SetEnabled(item StartupItem, enabled bool) error {
	switch item.Source {
	case SourceRegistryHKCU, SourceRegistryHKLM:
		if enabled {
			return EnableRegistry(item)
		}
		return DisableRegistry(item)
	case SourceStartupFolder:
		if enabled {
			return EnableStartupFile(item)
		}
		return DisableStartupFile(item)
	case SourceTaskScheduler:
		return SetTaskEnabled(taskPathFromID(item.ID), enabled)
	default:
		return fmt.Errorf("unknown source: %s", item.Source)
	}
}

// taskPathFromID extracts the Task Scheduler path from an item ID of the form
// "TaskScheduler:<path>".
func taskPathFromID(id string) string {
	const prefix = string(SourceTaskScheduler) + ":"
	return strings.TrimPrefix(id, prefix)
}
