package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/oisee/vibing-steampunk/internal/mcp"
	"github.com/spf13/cobra"
)

var destinationsFile string

func init() {
	rootCmd.Flags().StringVar(&destinationsFile, "destinations", "", "stdio SAP tool: DEV (default) and read-only QAS from destination.json")
}

// The file is data only. Never execute command/cwd, set process environment
// variables, or let a profile inject arbitrary server flags.
func loadDestinations(path string) (map[string]*mcp.Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var profiles map[string]struct {
		Env  map[string]string
		Args []string
	}
	if json.Unmarshal(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}), &profiles) != nil {
		return nil, errors.New("invalid destinations JSON")
	}
	out := map[string]*mcp.Config{}
	for _, name := range []string{"DEV", "QAS"} {
		p := profiles[name]
		e := p.Env
		c := &mcp.Config{Mode: "hyperfocused", Transport: "stdio", Build: sweepBuild(), BaseURL: strings.TrimRight(strings.TrimSpace(e["SAP_URL"]), "/"), Client: e["SAP_CLIENT"], Language: e["SAP_LANGUAGE"], Username: e["SAP_USER"], Password: e["SAP_PASSWORD"]}
		u, err := url.Parse(c.BaseURL)
		if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") || strings.TrimSpace(c.Username) == "" || strings.TrimSpace(c.Password) == "" {
			return nil, fmt.Errorf("%s: invalid SAP connection settings", name)
		}
		if c.Language == "" {
			c.Language = "EN"
		}
		if name == "DEV" && c.Client != "300" || name == "QAS" && c.Client != "888" {
			return nil, fmt.Errorf("%s: unexpected SAP client", name)
		}
		for _, arg := range p.Args {
			switch arg {
			case "--enable-transports":
				c.EnableTransports = true
			case "--allow-transportable-edits":
				c.AllowTransportableEdits = true
			case "--read-only":
				c.ReadOnly = true
			case "--transport-read-only":
				c.TransportReadOnly = true
			default:
				return nil, fmt.Errorf("%s: unsupported destination argument", name)
			}
		}
		if name == "QAS" {
			c.ReadOnly = true
			c.TransportReadOnly = true
			c.AllowTransportableEdits = false
		}
		out[name] = c
	}
	return out, nil
}

func serveDestinations(cmd *cobra.Command) error {
	if cmd.Flags().NFlag() != 1 {
		return errors.New("--destinations is a standalone stdio mode; set connection options in the file")
	}
	profiles, err := loadDestinations(destinationsFile)
	if err != nil {
		return err
	}
	return serveMCP(cmd, func() error { return mcp.ServeDestinations(profiles["DEV"], profiles["QAS"]) })
}
