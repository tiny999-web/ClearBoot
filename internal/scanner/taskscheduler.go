package scanner

import (
	"fmt"
	"sort"
	"strings"
	"time"

	ole "github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

var (
	clsidTaskScheduler = ole.NewGUID("{0f87369f-a4e5-4cfc-bd48-e102ca1851e1}")
	iidTaskService     = ole.NewGUID("{2faba4c7-4da9-4d33-b6cd-1d1392eefce6}")
)

// TaskTriggerKind tells what fired the task.
type TaskTriggerKind string

const (
	TriggerBoot  TaskTriggerKind = "Boot"
	TriggerLogon TaskTriggerKind = "Logon"
	TriggerOther TaskTriggerKind = "Other"
)

// TaskItem extends StartupItem with trigger info.
type TaskItem struct {
	StartupItem
	Trigger  TaskTriggerKind `json:"trigger"`
	TaskPath string          `json:"taskPath"`
	Author   string          `json:"author"`
	LastRun  string          `json:"lastRun"`
}

// ScanTaskScheduler enumerates tasks that fire at boot or logon.
func ScanTaskScheduler() ([]TaskItem, error) {
	// Try the COM TaskService first; fall back to schtasks.exe if unavailable.
	comItems, comErr := scanTaskSchedulerCOM()
	if comErr == nil {
		return comItems, nil
	}
	return ScanTaskSchedulerViaSchtasks()
}

func scanTaskSchedulerCOM() ([]TaskItem, error) {
	var items []TaskItem
	// COM must be initialized on this thread before any Task Scheduler call.
	if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err != nil {
		// S_FALSE (already initialized) surfaces as an error but is harmless.
		return nil, fmt.Errorf("CoInitializeEx: %w", err)
	}
	defer ole.CoUninitialize()

	svc, err := connectTaskService()
	if err != nil {
		return nil, err
	}
	defer svc.Release()

	root, err := getRootFolder(svc)
	if err != nil {
		return nil, err
	}
	defer root.Release()

	if err := walkTaskFolder(root, "", &items); err != nil {
		return nil, err
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

func connectTaskService() (*ole.IDispatch, error) {
	unknown, err := ole.CreateInstance(clsidTaskScheduler, iidTaskService)
	if err != nil {
		return nil, fmt.Errorf("create TaskScheduler instance: %w", err)
	}
	dispatch, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		unknown.Release()
		return nil, fmt.Errorf("query IDispatch: %w", err)
	}
	if _, err := oleutil.CallMethod(dispatch, "Connect"); err != nil {
		dispatch.Release()
		return nil, fmt.Errorf("TaskService.Connect: %w", err)
	}
	return dispatch, nil
}

func getRootFolder(svc *ole.IDispatch) (*ole.IDispatch, error) {
	folder, err := oleutil.CallMethod(svc, "GetFolder", `\`)
	if err != nil {
		return nil, fmt.Errorf("GetFolder root: %w", err)
	}
	return folder.ToIDispatch(), nil
}

// walkTaskFolder recursively collects tasks under a folder.
func walkTaskFolder(folder *ole.IDispatch, path string, items *[]TaskItem) error {
	// Skip Microsoft's own tasks; they are system-critical and vast.
	if path == `\Microsoft` || strings.HasPrefix(path, `\Microsoft\`) {
		return nil
	}

	tasksColl, err := oleutil.CallMethod(folder, "GetTasks", 0)
	if err != nil {
		return fmt.Errorf("GetTasks in %s: %w", path, err)
	}
	tasks := tasksColl.ToIDispatch()
	countVal, err := oleutil.GetProperty(tasks, "Count")
	if err != nil {
		tasks.Release()
		return fmt.Errorf("task count: %w", err)
	}
	count := int(countVal.Val)
	for i := 0; i < count; i++ {
		taskVar, err := oleutil.CallMethod(tasks, "Item", i)
		if err != nil {
			continue
		}
		task := taskVar.ToIDispatch()
		item, terr := collectTask(task, path)
		task.Release()
		if terr == nil && item != nil {
			*items = append(*items, *item)
		}
	}
	tasks.Release()

	// Recurse subfolders.
	foldersColl, err := oleutil.CallMethod(folder, "GetFolders", 0)
	if err != nil {
		return nil
	}
	folders := foldersColl.ToIDispatch()
	fCountVal, err := oleutil.GetProperty(folders, "Count")
	if err != nil {
		folders.Release()
		return nil
	}
	fCount := int(fCountVal.Val)
	for i := 0; i < fCount; i++ {
		fVar, err := oleutil.CallMethod(folders, "Item", i)
		if err != nil {
			continue
		}
		sub := fVar.ToIDispatch()
		nameVal, _ := oleutil.GetProperty(sub, "Name")
		subPath := path + `\` + nameVal.ToString()
		walkTaskFolder(sub, subPath, items)
		sub.Release()
	}
	folders.Release()
	return nil
}

// collectTask extracts trigger/enabled info from a registered task.
func collectTask(task *ole.IDispatch, folderPath string) (*TaskItem, error) {
	nameVal, err := oleutil.GetProperty(task, "Name")
	if err != nil {
		return nil, err
	}
	pathVal, err := oleutil.GetProperty(task, "Path")
	if err != nil {
		return nil, err
	}
	enabledVal, err := oleutil.GetProperty(task, "Enabled")
	if err != nil {
		return nil, err
	}
	defVar, err := oleutil.CallMethod(task, "Definition")
	if err != nil {
		return nil, err
	}
	def := defVar.ToIDispatch()
	defer def.Release()

	kind, author := inspectDefinition(def)
	// Only keep boot/logon tasks to keep the list meaningful.
	if kind == "" {
		return nil, nil
	}
	state := StateEnabled
	if enabledVal.Val == 0 {
		state = StateDisabled
	}
	return &TaskItem{
		StartupItem: StartupItem{
			ID:       string(SourceTaskScheduler) + ":" + pathVal.ToString(),
			Name:     nameVal.ToString(),
			Path:     taskPathToExe(def),
			Source:   SourceTaskScheduler,
			State:    state,
			Location: folderPath,
		},
		Trigger:  TaskTriggerKind(kind),
		TaskPath: pathVal.ToString(),
		Author:   author,
		LastRun:  lastRunTime(task),
	}, nil
}

// inspectDefinition returns trigger kind and author from a task definition.
func inspectDefinition(def *ole.IDispatch) (kind string, author string) {
	triggersVar, err := oleutil.GetProperty(def, "Triggers")
	if err != nil {
		return "", ""
	}
	triggers := triggersVar.ToIDispatch()
	defer triggers.Release()
	tCountVal, err := oleutil.GetProperty(triggers, "Count")
	if err != nil {
		return "", ""
	}
	tCount := int(tCountVal.Val)
	for i := 0; i < tCount; i++ {
		tVar, err := oleutil.CallMethod(triggers, "Item", i)
		if err != nil {
			continue
		}
		trig := tVar.ToIDispatch()
		typeVal, _ := oleutil.GetProperty(trig, "Type")
		trig.Release()
		switch typeVal.Val {
		case 9: // TASK_TRIGGER_BOOT
			return string(TriggerBoot), ""
		case 5: // TASK_TRIGGER_LOGON
			return string(TriggerLogon), ""
		}
	}
	regInfoVar, err := oleutil.GetProperty(def, "RegistrationInfo")
	if err == nil {
		regInfo := regInfoVar.ToIDispatch()
		authorVal, _ := oleutil.GetProperty(regInfo, "Author")
		regInfo.Release()
		author = authorVal.ToString()
	}
	return "", author
}

// taskPathToExe reads the action executable from a task definition.
func taskPathToExe(def *ole.IDispatch) string {
	actionsVar, err := oleutil.GetProperty(def, "Actions")
	if err != nil {
		return ""
	}
	actions := actionsVar.ToIDispatch()
	defer actions.Release()
	aVar, err := oleutil.CallMethod(actions, "Item", 0)
	if err != nil {
		return ""
	}
	action := aVar.ToIDispatch()
	defer action.Release()
	pathVal, _ := oleutil.GetProperty(action, "Path")
	return pathVal.ToString()
}

// lastRunTime returns a formatted LastRunTime string for a registered task.
func lastRunTime(task *ole.IDispatch) string {
	lastRunVar, err := oleutil.GetProperty(task, "LastRunTime")
	if err != nil {
		return ""
	}
	raw := lastRunVar.Value()
	t, ok := raw.(time.Time)
	if !ok {
		return ""
	}
	if t.IsZero() {
		return "Never"
	}
	return t.Format("2006-01-02 15:04")
}
