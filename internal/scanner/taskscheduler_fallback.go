package scanner

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os/exec"
	"strings"
)

// Schedule Type strings emitted by schtasks that map to startup-relevant triggers.
const (
	scheduleAtLogon   = "logon"
	scheduleAtStartup = "startup"
)

// ScanTaskSchedulerViaSchtasks enumerates startup-relevant tasks using
// schtasks.exe CSV output. Used when the TaskScheduler COM class is unavailable.
func ScanTaskSchedulerViaSchtasks() ([]TaskItem, error) {
	out, err := exec.Command("schtasks", "/query", "/fo", "CSV", "/v").Output()
	if err != nil {
		return nil, fmt.Errorf("schtasks query: %w", err)
	}
	// schtasks emits UTF-16LE with a BOM; strip any leading BOM bytes.
	data := bytes.TrimPrefix(out, []byte{0xFF, 0xFE})
	data = bytes.TrimPrefix(data, []byte{0xFE, 0xFF})
	// Also drop a UTF-8 BOM if present.
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse schtasks CSV: %w", err)
	}
	if len(records) < 1 {
		return nil, nil
	}

	idx := schtasksColumnIndex(records[0])
	seen := map[string]bool{}
	var items []TaskItem
	for _, rec := range records[1:] {
		taskPath := fieldAt(rec, idx.taskName)
		if taskPath == "" || seen[taskPath] {
			continue
		}
		// Repeated header rows appear between folder sections; skip them.
		if strings.EqualFold(taskPath, "TaskName") {
			continue
		}
		seen[taskPath] = true
		if strings.HasPrefix(taskPath, `\Microsoft\`) || taskPath == `\Microsoft` {
			continue
		}
		kind := mapScheduleType(fieldAt(rec, idx.scheduleType))
		if kind == "" {
			continue
		}
		items = append(items, buildTaskItem(taskPath, kind, rec, idx))
	}
	return items, nil
}

type schtasksCols struct {
	taskName     int
	author       int
	taskToRun    int
	scheduleType int
	lastRun      int
	state        int
}

func schtasksColumnIndex(header []string) schtasksCols {
	find := func(name string) int {
		for i, h := range header {
			if strings.EqualFold(strings.TrimSpace(h), name) {
				return i
			}
		}
		return -1
	}
	return schtasksCols{
		taskName:     find("TaskName"),
		author:       find("Author"),
		taskToRun:    find("Task To Run"),
		scheduleType: find("Schedule Type"),
		lastRun:      find("Last Run Time"),
		state:        find("Scheduled Task State"),
	}
}

func fieldAt(rec []string, i int) string {
	if i < 0 || i >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[i])
}

// mapScheduleType converts a Schedule Type string to a trigger kind, or "" if
// the task isn't startup-relevant.
func mapScheduleType(s string) TaskTriggerKind {
	norm := strings.ToLower(strings.TrimSpace(s))
	switch {
	case strings.Contains(norm, scheduleAtStartup):
		return TriggerBoot
	case strings.Contains(norm, scheduleAtLogon):
		return TriggerLogon
	}
	return ""
}

func buildTaskItem(taskPath string, kind TaskTriggerKind, rec []string, idx schtasksCols) TaskItem {
	state := StateEnabled
	// "Scheduled Task State" is "Enabled" or "Disabled".
	if strings.EqualFold(fieldAt(rec, idx.state), "Disabled") {
		state = StateDisabled
	}
	lastRun := fieldAt(rec, idx.lastRun)
	if lastRun == "N/A" {
		lastRun = "Never"
	}
	return TaskItem{
		StartupItem: StartupItem{
			ID:       string(SourceTaskScheduler) + ":" + taskPath,
			Name:     leafOf(taskPath),
			Path:     fieldAt(rec, idx.taskToRun),
			Source:   SourceTaskScheduler,
			State:    state,
			Location: folderOf(taskPath),
		},
		Trigger:  TaskTriggerKind(kind),
		TaskPath: taskPath,
		Author:   fieldAt(rec, idx.author),
		LastRun:  lastRun,
	}
}

func folderOf(taskPath string) string {
	i := strings.LastIndexByte(taskPath, '\\')
	if i <= 0 {
		return `\`
	}
	return taskPath[:i]
}

func leafOf(taskPath string) string {
	i := strings.LastIndexByte(taskPath, '\\')
	if i < 0 {
		return taskPath
	}
	return taskPath[i+1:]
}
