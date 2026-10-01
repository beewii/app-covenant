package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommandConfigurationAndReport(t *testing.T) {
	for _, tc := range []struct {
		name   string
		args   []string
		report bool
		want   int
	}{
		{"help", []string{"--help"}, false, 0},
		{"unknown-option", []string{"--secret@example.test"}, false, 2},
		{"invalid-duration", []string{"--timeout", "secret@example.test"}, false, 2},
		{"unsupported-profile", []string{"--cert", "fixture", "--key", "fixture", "--profile", "secret@example.test"}, true, 2},
		{"zero-timeout", []string{"--cert", "fixture", "--key", "fixture", "--timeout", "0s"}, false, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "report.json")
			args := append(tc.args, "--report", path)
			var out, diagnostics bytes.Buffer
			if got := run(context.Background(), args, &out, &diagnostics); got != tc.want {
				t.Fatalf("exit=%d", got)
			}
			if strings.Contains(out.String()+diagnostics.String(), "secret@example.test") {
				t.Fatal("input leaked")
			}
			data, err := os.ReadFile(path)
			if tc.report {
				if err != nil {
					t.Fatal(err)
				}
				var report struct {
					Exit int `json:"exit_code"`
				}
				if json.Unmarshal(data, &report) != nil || report.Exit != 2 || strings.Contains(string(data), "secret@example.test") {
					t.Fatal("invalid sanitized report")
				}
			}
		})
	}
}
func TestReportDestinationFailure(t *testing.T) {
	var out, diagnostics bytes.Buffer
	code := run(context.Background(), []string{"--cert", "fixture", "--key", "fixture", "--report", filepath.Join(t.TempDir(), "absent", "report.json")}, &out, &diagnostics)
	if code != 2 || !strings.Contains(diagnostics.String(), "Cannot open report") {
		t.Fatal("report destination failure not handled")
	}
}
