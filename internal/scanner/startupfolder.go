package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/sys/windows/registry"
)

type folderScope struct {
	userRoot string
	baseDir  string
	disDir   string
	display  string
}

func resolveFolderScopes() ([]folderScope, error) {
	var scopes []folderScope

	// Current user startup folder.
	userProfile := os.Getenv("USERPROFILE")
	if userProfile != "" {
		base := filepath.Join(userProfile, "AppData", "Roaming", "Microsoft", "Windows", "Start Menu", "Programs", "Startup")
		scopes = append(scopes, folderScope{
			userRoot: userProfile,
			baseDir:  base,
			disDir:   filepath.Join(base, DisabledFolderName),
			display:  base,
		})
	}

	// All users (common) startup folder via CSIDL_COMMON_STARTUP.
	common, err := knownFolderPath(commonStartupGUID)
	if err == nil && common != "" {
		scopes = append(scopes, folderScope{
			userRoot: "",
			baseDir:  common,
			disDir:   filepath.Join(common, DisabledFolderName),
			display:  common,
		})
	}
	return scopes, nil
}

// ScanStartupFolders reads .lnk / .exe / .bat files in the startup folders.
func ScanStartupFolders() ([]StartupItem, error) {
	scopes, err := resolveFolderScopes()
	if err != nil {
		return nil, err
	}
	var items []StartupItem
	for _, scope := range scopes {
		if err := scanFolder(scope.baseDir, scope.display, StateEnabled, scope.baseDir, &items); err != nil {
			return nil, err
		}
		_ = scanFolder(scope.disDir, filepath.Join(scope.display, DisabledFolderName), StateDisabled, scope.baseDir, &items)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

// scanFolder walks dir. baseDir is the canonical enabled location used to build
// a stable, state-independent ID so a disabled item can still be found to re-enable.
func scanFolder(dir, display string, state State, baseDir string, items *[]StartupItem) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read dir %s: %w", dir, err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		// Skip shell configuration files that are not real startup entries.
		if strings.EqualFold(e.Name(), "desktop.ini") {
			continue
		}
		*items = append(*items, StartupItem{
			ID:       string(SourceStartupFolder) + ":" + baseDir + ":" + e.Name(),
			Name:     e.Name(),
			Path:     filepath.Join(dir, e.Name()),
			Source:   SourceStartupFolder,
			State:    state,
			Location: display,
		})
	}
	return nil
}

// knownFolderPath resolves a known folder GUID via the registry.
func knownFolderPath(guid string) (string, error) {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\Shell Folders`, registry.QUERY_VALUE)
	if err != nil {
		return "", err
	}
	defer key.Close()
	val, _, err := key.GetStringValue(guid)
	return val, err
}

// commonStartupGUID is the Shell Folders value name for the common startup folder.
const commonStartupGUID = "Common Startup"
