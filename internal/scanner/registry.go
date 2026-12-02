package scanner

import (
	"fmt"
	"sort"
	"strings"

	"golang.org/x/sys/windows/registry"
)

type regScope struct {
	root    registry.Key
	label   Source
	runPath string
	disPath string
	display string
}

var regScopes = []regScope{
	{
		root:    registry.CURRENT_USER,
		label:   SourceRegistryHKCU,
		runPath: `Software\Microsoft\Windows\CurrentVersion\Run`,
		disPath: `Software\Microsoft\Windows\CurrentVersion\Run_Disabled`,
		display: "HKEY_CURRENT_USER",
	},
	{
		root:    registry.LOCAL_MACHINE,
		label:   SourceRegistryHKLM,
		runPath: `Software\Microsoft\Windows\CurrentVersion\Run`,
		disPath: `Software\Microsoft\Windows\CurrentVersion\Run_Disabled`,
		display: "HKEY_LOCAL_MACHINE",
	},
}

// ScanRegistry reads enabled (Run) and disabled (Run_Disabled) values.
func ScanRegistry() ([]StartupItem, error) {
	var items []StartupItem
	for _, scope := range regScopes {
		if err := scanRegKey(scope, scope.runPath, StateEnabled, &items); err != nil {
			return nil, err
		}
		// Disabled scope may not exist; that's fine.
		_ = scanRegKey(scope, scope.disPath, StateDisabled, &items)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

func scanRegKey(scope regScope, path string, state State, items *[]StartupItem) error {
	key, err := registry.OpenKey(scope.root, path, registry.QUERY_VALUE)
	if err != nil {
		if err == registry.ErrNotExist {
			return nil
		}
		return fmt.Errorf("open %s\\%s: %w", scope.display, path, err)
	}
	defer key.Close()

	names, err := key.ReadValueNames(-1)
	if err != nil {
		return fmt.Errorf("read value names in %s\\%s: %w", scope.display, path, err)
	}
	for _, name := range names {
		val, valType, err := key.GetStringValue(name)
		if err != nil {
			// Skip non-string values (rare) but don't fail the whole scan.
			_ = valType
			continue
		}
		displayName := name
		if state == StateDisabled {
			displayName = strings.TrimSuffix(name, DisabledSuffix)
		}
		*items = append(*items, StartupItem{
			// ID uses the canonical Run path + display name so it stays stable
			// whether the value currently lives in Run or Run_Disabled.
			ID:       string(scope.label) + ":" + scope.runPath + ":" + displayName,
			Name:     displayName,
			Path:     val,
			Source:   scope.label,
			State:    state,
			Location: scope.display + "\\" + path,
		})
	}
	return nil
}
