package scanner

// Source identifies where a startup item was found.
type Source string

const (
	SourceRegistryHKCU  Source = "HKCU"
	SourceRegistryHKLM  Source = "HKLM"
	SourceStartupFolder Source = "StartupFolder"
	SourceTaskScheduler Source = "TaskScheduler"
)

// State is the enabled/disabled state of an item.
type State string

const (
	StateEnabled  State = "Enabled"
	StateDisabled State = "Disabled"
)

// StartupItem is a single detected startup entry.
type StartupItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	Source   Source `json:"source"`
	State    State  `json:"state"`
	Location string `json:"location"`
	Trigger  string `json:"trigger,omitempty"`
	LastRun  string `json:"lastRun,omitempty"`
	Author   string `json:"author,omitempty"`
}

// DisabledSuffix is appended to registry value names when disabling.
const DisabledSuffix = "_disabled"

// DisabledFolderName is the subfolder used to park disabled startup files.
const DisabledFolderName = "Startup_Disabled"
