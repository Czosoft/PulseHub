package main

import (
	"context"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/eventlog"
)

const serviceName = "PulseHubAgent"

func init() {
	runService = func(path string) error {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		if err := os.Chdir(filepath.Dir(exe)); err != nil {
			return err
		}
		return svc.Run(serviceName, windowsAgent{path})
	}
}

type windowsAgent struct{ path string }

func (s windowsAgent) Execute(_ []string, controls <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	changes <- svc.Status{State: svc.StartPending, WaitHint: 10000}
	events, err := eventlog.Open(serviceName)
	if err != nil {
		return true, 1
	}
	defer events.Close()
	a, err := loadAgent(s.path)
	if err != nil {
		events.Error(1, "Cannot load agent configuration: "+err.Error())
		return true, 2
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		// An unreachable Hub should not flood the Application log.
		failed := false
		a.run(ctx, false, func(err error) {
			if err == nil {
				events.Info(2, "Hub accepted report (mTLS)")
			} else if !failed {
				events.Warning(3, "Report failed; retrying every 30 seconds: "+err.Error())
			}
			failed = err != nil
		})
	}()
	changes <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for c := range controls {
		switch c.Cmd {
		case svc.Interrogate:
			changes <- c.CurrentStatus
		case svc.Stop, svc.Shutdown:
			changes <- svc.Status{State: svc.StopPending, WaitHint: 10000}
			cancel()
			<-done
			return false, 0
		}
	}
	return true, 3
}
