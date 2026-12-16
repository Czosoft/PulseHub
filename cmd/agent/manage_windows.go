package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

//go:embed manage.ps1
var managementScript string

func init() {
	manageService = manageWindowsService
}

func manageWindowsService(action string) error {
	switch action {
	case "install", "migrate", "status", "start", "stop", "restart", "uninstall":
	default:
		return fmt.Errorf("unknown command %q; see agent.exe -help", action)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	// Keep paths (including spaces and quotes) out of the PowerShell source.
	ps := filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.Command(ps, "-NoProfile", "-NonInteractive", "-Command", managementScript)
	cmd.Dir = system
	cmd.Env = append(os.Environ(), "PULSEHUB_EXE="+exe, "PULSEHUB_ACTION="+action)
	// A parent PowerShell 7 process can otherwise shadow Windows PowerShell modules.
	for i, v := range cmd.Env {
		if strings.HasPrefix(strings.ToUpper(v), "PSMODULEPATH=") {
			cmd.Env[i] = "PSModulePath=" + filepath.Join(filepath.Dir(ps), "Modules")
		}
	}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s failed: %w", action, err)
	}
	return nil
}
