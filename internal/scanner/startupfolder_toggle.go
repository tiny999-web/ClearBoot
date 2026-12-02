package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DisableStartupFile moves a startup file into the Startup_Disabled subfolder.
func DisableStartupFile(item StartupItem) error {
	scopes, err := resolveFolderScopes()
	if err != nil {
		return err
	}
	for _, scope := range scopes {
		if filepath.Dir(item.Path) == scope.baseDir {
			if err := os.MkdirAll(scope.disDir, 0o755); err != nil {
				return fmt.Errorf("create disabled dir: %w", err)
			}
			dest := filepath.Join(scope.disDir, item.Name)
			if err := os.Rename(item.Path, dest); err != nil {
				return fmt.Errorf("move to disabled: %w", err)
			}
			return nil
		}
	}
	return fmt.Errorf("item %s is not in a known enabled startup folder", item.Path)
}

// EnableStartupFile moves a startup file back out of Startup_Disabled.
func EnableStartupFile(item StartupItem) error {
	scopes, err := resolveFolderScopes()
	if err != nil {
		return err
	}
	for _, scope := range scopes {
		if filepath.Dir(item.Path) == scope.disDir {
			dest := filepath.Join(scope.baseDir, strings.TrimPrefix(item.Name, DisabledSuffix+"_"))
			if err := os.Rename(item.Path, dest); err != nil {
				return fmt.Errorf("restore from disabled: %w", err)
			}
			return nil
		}
	}
	return fmt.Errorf("item %s is not in a known disabled folder", item.Path)
}
