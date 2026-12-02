package scanner

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/go-ole/go-ole/oleutil"
)

// SetTaskEnabled enables or disables a scheduled task by its path.
// taskPath is the full path returned in TaskItem.TaskPath (e.g. `\MyVendor\Update`).
func SetTaskEnabled(taskPath string, enabled bool) error {
	if taskPath == "" {
		return fmt.Errorf("empty task path")
	}
	if err := setTaskEnabledCOM(taskPath, enabled); err != nil {
		// Fall back to schtasks.exe when COM is unavailable.
		return setTaskEnabledSchtasks(taskPath, enabled)
	}
	return nil
}

func setTaskEnabledCOM(taskPath string, enabled bool) error {
	svc, err := connectTaskService()
	if err != nil {
		return err
	}
	defer svc.Release()

	folderPath, leaf := splitTaskPath(taskPath)
	folderVar, err := oleutil.CallMethod(svc, "GetFolder", folderPath)
	if err != nil {
		return fmt.Errorf("GetFolder %s: %w", folderPath, err)
	}
	folder := folderVar.ToIDispatch()
	defer folder.Release()

	taskVar, err := oleutil.CallMethod(folder, "GetTask", leaf)
	if err != nil {
		return fmt.Errorf("GetTask %s: %w", leaf, err)
	}
	task := taskVar.ToIDispatch()
	defer task.Release()

	defVar, err := oleutil.CallMethod(task, "Definition")
	if err != nil {
		return fmt.Errorf("Definition: %w", err)
	}
	def := defVar.ToIDispatch()
	defer def.Release()

	if _, err := oleutil.PutProperty(def, "Enabled", enabled); err != nil {
		return fmt.Errorf("set Enabled: %w", err)
	}

	// RegisterTaskDefinition(path, definition, updateFlag, userId, password, logonType, sddl)
	const flags = 0x00000006 // TASK_VALIDATE_ONLY | TASK_UPDATE
	_, err = oleutil.CallMethod(
		task, "RegisterTaskDefinition",
		taskPath, def, flags, "", "", 0, nil,
	)
	if err != nil {
		// Some tasks reject flags; retry with TASK_UPDATE only.
		_, err = oleutil.CallMethod(
			task, "RegisterTaskDefinition",
			taskPath, def, 0x00000004, "", "", 0, nil,
		)
		if err != nil {
			return fmt.Errorf("RegisterTaskDefinition: %w", err)
		}
	}
	return nil
}

// setTaskEnabledSchtasks toggles a task using schtasks.exe /change.
func setTaskEnabledSchtasks(taskPath string, enabled bool) error {
	state := "/disable"
	if enabled {
		state = "/enable"
	}
	out, err := exec.Command("schtasks", "/change", "/tn", taskPath, state).CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks %s: %v: %s", state, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// splitTaskPath returns (folderPath, leafName). Input like `\Vendor\Task`.
func splitTaskPath(p string) (string, string) {
	// Parent folder includes the trailing separator so `\Vendor\Task` -> `\Vendor\`, `Task`.
	i := strings.LastIndexByte(p, '\\')
	if i < 0 {
		return `\`, p
	}
	return p[:i+1], p[i+1:]
}
