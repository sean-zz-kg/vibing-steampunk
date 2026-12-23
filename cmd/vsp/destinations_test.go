package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDestinationProfiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "destination.json")
	const sample = `{"DEV":{"args":["--enable-transports","--allow-transportable-edits"],"env":{"SAP_URL":"http://dev.example","SAP_CLIENT":"300","SAP_USER":"a","SAP_PASSWORD":"example"}},"QAS":{"args":["--allow-transportable-edits"],"env":{"SAP_URL":"http://qas.example","SAP_CLIENT":"888","SAP_USER":"b","SAP_PASSWORD":"example"}}}`
	write := func(data string) {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(sample)
	cfg, err := loadDestinations(path)
	if err != nil {
		t.Fatal(err)
	}
	d, q := cfg["DEV"], cfg["QAS"]
	if d.ReadOnly || !d.EnableTransports || !d.AllowTransportableEdits || !q.ReadOnly || !q.TransportReadOnly || q.AllowTransportableEdits || q.Username == d.Username {
		t.Fatal("incorrect profile isolation")
	}
	for _, bad := range []string{"{}", strings.Replace(sample, "888", "300", 1), strings.Replace(sample, "--enable-transports", "--unknown", 1), strings.Replace(sample, "http://dev.example", "", 1)} {
		write(bad)
		if _, err := loadDestinations(path); err == nil {
			t.Error("invalid config accepted")
		}
	}
}
