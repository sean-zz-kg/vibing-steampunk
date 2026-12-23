package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/oisee/vibing-steampunk/internal/mcp"
	"github.com/spf13/cobra"
)

var destinationsFile string

var (
	destinationClient   = regexp.MustCompile("^[0-9]{3}$")
	destinationLanguage = regexp.MustCompile("^[A-Za-z]{2}$")
)

func init() {
	rootCmd.Flags().StringVar(&destinationsFile, "destinations", "", "stdio SAP tool: load named connections from a JSON file")
}

// The file is data only. Never execute command/cwd, set process environment
// variables, or let a profile inject arbitrary server flags.
func loadDestinations(path string) (map[string]*mcp.Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var profiles map[string]struct {
		Default bool
		Env     map[string]string
		Args    []string
	}
	if json.Unmarshal(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}), &profiles) != nil {
		return nil, errors.New("invalid destinations JSON")
	}
	out := map[string]*mcp.Config{}
	if len(profiles) == 0 {
		return nil, errors.New("at least one destination is required")
	}
	hasDefault := false
	for name, p := range profiles {
		if name == "" || strings.TrimSpace(name) != name || strings.ContainsAny(name, "\r\n\t") {
			return nil, errors.New("invalid destination name")
		}
		if p.Default && hasDefault {
			return nil, errors.New("only one default destination is allowed")
		}
		hasDefault = hasDefault || p.Default
		e := p.Env
		c := &mcp.Config{
			DefaultDestination: p.Default, Mode: "hyperfocused", Transport: "stdio", Build: sweepBuild(),
			BaseURL:  strings.TrimRight(strings.TrimSpace(e["SAP_URL"]), "/"),
			Client:   strings.TrimSpace(e["SAP_CLIENT"]),
			Language: strings.TrimSpace(e["SAP_LANGUAGE"]),
			Username: e["SAP_USER"], Password: e["SAP_PASSWORD"],
		}
		u, err := url.Parse(c.BaseURL)
		if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") || strings.TrimSpace(c.Username) == "" || strings.TrimSpace(c.Password) == "" {
			return nil, fmt.Errorf("%s: invalid SAP connection settings", name)
		}
		if !destinationClient.MatchString(c.Client) {
			return nil, fmt.Errorf("%s: SAP_CLIENT is required and must contain three digits", name)
		}
		if !destinationLanguage.MatchString(c.Language) {
			return nil, fmt.Errorf("%s: SAP_LANGUAGE is required and must contain two letters", name)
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
		if c.ReadOnly {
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
	return serveMCP(cmd, func() error { return mcp.ServeDestinations(profiles) })
}
