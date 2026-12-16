package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"pulsehub/internal/wire"
	"runtime"
	"time"
)

type agent struct {
	client   *http.Client
	endpoint string
}

func (a *agent) report(ctx context.Context) error {
	m, err := sample()
	if err != nil {
		return err
	}
	m.OS = runtime.GOOS
	if err := m.SummarizeVolumes(); err != nil {
		return err
	}
	if len(m.Volumes) > wire.MaxVolumes {
		m.Volumes = m.Volumes[:wire.MaxVolumes]
	}
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", a.endpoint, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 204 {
		return fmt.Errorf("hub: %s", res.Status)
	}
	return nil
}

func loadAgent(path string) (*agent, error) {
	var c wire.Config
	data, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	if e = json.Unmarshal(data, &c); e != nil {
		return nil, e
	}
	u, e := url.Parse(c.Endpoint)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return nil, fmt.Errorf("expected HTTPS endpoint")
	}
	client, e := c.Client()
	if e != nil {
		return nil, e
	}
	return &agent{client, c.Endpoint}, nil
}

func (a *agent) run(ctx context.Context, once bool, notify func(error)) error {
	defer a.client.CloseIdleConnections()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	ok := false
	for {
		err := a.report(ctx)
		if ctx.Err() != nil {
			return nil
		}
		if once && err != nil {
			return err
		}
		if err != nil || !ok {
			notify(err)
		}
		ok = err == nil
		if once {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

// Only the Windows build registers a service entry point.
var runService func(string) error
var manageService func(string) error

func main() {
	defaultConfig := "agent.json"
	if manageService != nil {
		exe, err := os.Executable()
		if err != nil {
			log.Fatal(err)
		}
		defaultConfig = filepath.Join(filepath.Dir(exe), "agent.json")
		flag.Usage = func() {
			fmt.Fprintln(flag.CommandLine.Output(), "agent.exe start     Run in the foreground (Ctrl+C to stop)\nagent.exe install   Register and start the Windows service here\nagent.exe uninstall Remove the service, keeping the files\nUses agent.json next to this executable.")
			flag.PrintDefaults()
		}
	}
	path := flag.String("config", defaultConfig, "node credentials")
	once := flag.Bool("once", false, "report once and exit")
	check := flag.Bool("check", false, "validate configuration without reporting")
	var service bool
	if runService != nil {
		flag.BoolVar(&service, "service", false, "run under Windows Service Control Manager")
	}
	flag.Parse()
	if flag.NArg() != 0 {
		if manageService == nil || flag.NFlag() != 0 || flag.NArg() != 1 {
			flag.Usage()
			os.Exit(2)
		}
		if flag.Arg(0) != "start" {
			if err := manageService(flag.Arg(0)); err != nil {
				log.Fatal(err)
			}
			return
		}
		log.Print("Starting PulseHub Agent. Press Ctrl+C to stop.")
	}
	if service {
		if *check || *once {
			log.Fatal("-service cannot be combined with -check or -once")
		}
		if err := runService(*path); err != nil {
			log.Fatal(err)
		}
		return
	}
	a, err := loadAgent(*path)
	if err != nil {
		log.Fatal(err)
	}
	if *check {
		return
	}
	if err := a.run(context.Background(), *once, func(err error) {
		if err != nil {
			log.Print(err)
		} else {
			log.Print("Hub accepted report (mTLS)")
		}
	}); err != nil {
		log.Fatal(err)
	}
}
