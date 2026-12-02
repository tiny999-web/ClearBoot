package scanner

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// findRegScope locates the scope for a registry item by its Source label.
func findRegScope(label Source) (regScope, bool) {
	for _, s := range regScopes {
		if s.label == label {
			return s, true
		}
	}
	return regScope{}, false
}

// EnableRegistry moves a value from Run_Disabled back to Run.
func EnableRegistry(item StartupItem) error {
	scope, ok := findRegScope(item.Source)
	if !ok {
		return fmt.Errorf("unknown registry scope: %s", item.Source)
	}
	disName := item.Name + DisabledSuffix
	// Read value from disabled key.
	disKey, err := registry.OpenKey(scope.root, scope.disPath, registry.QUERY_VALUE)
	if err != nil {
		return fmt.Errorf("open disabled key: %w", err)
	}
	val, _, err := disKey.GetStringValue(disName)
	disKey.Close()
	if err != nil {
		return fmt.Errorf("read disabled value %q: %w", disName, err)
	}
	// Write into Run.
	runKey, err := registry.OpenKey(scope.root, scope.runPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open Run key for write: %w", err)
	}
	defer runKey.Close()
	if err := runKey.SetStringValue(item.Name, val); err != nil {
		return fmt.Errorf("write Run value: %w", err)
	}
	// Delete from Run_Disabled.
	disDelKey, err := registry.OpenKey(scope.root, scope.disPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open disabled key for delete: %w", err)
	}
	defer disDelKey.Close()
	if err := disDelKey.DeleteValue(disName); err != nil {
		return fmt.Errorf("delete disabled value: %w", err)
	}
	return nil
}

// DisableRegistry moves a value from Run to Run_Disabled.
func DisableRegistry(item StartupItem) error {
	scope, ok := findRegScope(item.Source)
	if !ok {
		return fmt.Errorf("unknown registry scope: %s", item.Source)
	}
	runKey, err := registry.OpenKey(scope.root, scope.runPath, registry.QUERY_VALUE)
	if err != nil {
		return fmt.Errorf("open Run key: %w", err)
	}
	val, _, err := runKey.GetStringValue(item.Name)
	runKey.Close()
	if err != nil {
		// Already disabled? try disabled-name lookup.
		if strings.HasSuffix(item.Name, DisabledSuffix) {
			return fmt.Errorf("value already disabled")
		}
		return fmt.Errorf("read Run value %q: %w", item.Name, err)
	}
	disKey, _, err := registry.CreateKey(scope.root, scope.disPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("create Run_Disabled key: %w", err)
	}
	defer disKey.Close()
	disName := item.Name + DisabledSuffix
	if err := disKey.SetStringValue(disName, val); err != nil {
		return fmt.Errorf("write disabled value: %w", err)
	}
	runDelKey, err := registry.OpenKey(scope.root, scope.runPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open Run key for delete: %w", err)
	}
	defer runDelKey.Close()
	if err := runDelKey.DeleteValue(item.Name); err != nil {
		return fmt.Errorf("delete Run value: %w", err)
	}
	return nil
}
