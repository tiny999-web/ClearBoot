package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"text/tabwriter"

	"ClearBoot/internal/scanner"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "list":
		runList(args)
	case "enable":
		runToggle(args, true)
	case "disable":
		runToggle(args, false)
	case "elevate":
		// Internal: relaunch self as admin for a real command.
		restartElevated(args)
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Println(`ClearBoot - Windows startup manager

Usage:
  clearboot list                 Scan registry, startup folders and Task Scheduler
  clearboot list --tasks=false   Skip Task Scheduler scan
  clearboot list --json          Output machine-readable JSON
  clearboot enable  <ID>         Re-enable a disabled item (admin)
  clearboot disable <ID>         Disable an item (admin)

Notes:
  Modifying HKLM, common startup folders or scheduled tasks requires elevation.
  ClearBoot will relaunch itself via UAC when needed.`)
}

func runList(args []string) {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "output JSON")
	withTasks := fs.Bool("tasks", true, "include Task Scheduler scan")
	fs.Parse(args)

	items, err := scanner.ScanAll(*withTasks)
	if err != nil {
		fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
		os.Exit(1)
	}
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(items); err != nil {
			fmt.Fprintf(os.Stderr, "encode error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "STATE\tSOURCE\tNAME\tPATH")
	for _, it := range items {
		marker := " "
		if it.State == scanner.StateDisabled {
			marker = "x"
		}
		fmt.Fprintf(tw, "[%s]\t%s\t%s\t%s\n", marker, it.Source, it.Name, it.Path)
	}
	tw.Flush()
	fmt.Printf("\n%d item(s) found.\n", len(items))
}

func runToggle(args []string, enable bool) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: clearboot enable|disable <ID>")
		os.Exit(1)
	}
	id := args[0]
	if !scanner.IsElevated() {
		fmt.Println("Not elevated. Relaunching with UAC prompt...")
		sub := "disable"
		if enable {
			sub = "enable"
		}
		if err := scanner.RestartAsAdmin([]string{sub, id}); err != nil {
			fmt.Fprintf(os.Stderr, "elevation failed: %v\n", err)
			os.Exit(1)
		}
		return
	}
	if err := applyToggle(id, enable); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func applyToggle(id string, enable bool) error {
	item, err := findItemByID(id)
	if err != nil {
		return err
	}
	if err := scanner.SetEnabled(item, enable); err != nil {
		return err
	}
	verb := "Disabled"
	if enable {
		verb = "Enabled"
	}
	fmt.Printf("%s: %s (%s)\n", verb, item.Name, item.Source)
	return nil
}

// findItemByID re-scans all sources to locate an item by its ID.
func findItemByID(id string) (scanner.StartupItem, error) {
	items, err := scanner.ScanAll(true)
	if err != nil {
		return scanner.StartupItem{}, err
	}
	for _, it := range items {
		if it.ID == id {
			return it, nil
		}
	}
	return scanner.StartupItem{}, fmt.Errorf("item not found: %s", id)
}

func restartElevated(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "elevate: missing subcommand")
		os.Exit(1)
	}
	if err := scanner.RestartAsAdmin(args); err != nil {
		fmt.Fprintf(os.Stderr, "elevation failed: %v\n", err)
		os.Exit(1)
	}
}
