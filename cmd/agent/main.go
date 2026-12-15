package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"pulsehub/internal/wire"
	"runtime"
	"time"
)

func report(client *http.Client, endpoint string) error {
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
	res, err := client.Post(endpoint, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 204 {
		return fmt.Errorf("hub: %s", res.Status)
	}
	return nil
}
func main() {
	path := flag.String("config", "agent.json", "node credentials")
	once := flag.Bool("once", false, "report once and exit")
	flag.Parse()
	var c wire.Config
	data, e := os.ReadFile(*path)
	if e != nil {
		log.Fatal(e)
	}
	if e = json.Unmarshal(data, &c); e != nil {
		log.Fatal(e)
	}
	u, e := url.Parse(c.Endpoint)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		log.Fatal("expected HTTPS endpoint")
	}
	client, e := c.Client()
	if e != nil {
		log.Fatal(e)
	}
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	ok := false
	for {
		if err := report(client, c.Endpoint); err != nil {
			if *once {
				log.Fatal(err)
			}
			log.Print(err)
			ok = false
		} else if !ok {
			log.Print("Hub accepted report (mTLS)")
			ok = true
		}
		if *once {
			return
		}
		<-ticker.C
	}
}
