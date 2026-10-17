package main

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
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
					Exit    int    `json:"exit_code"`
					Profile string `json:"profile"`
				}
				if json.Unmarshal(data, &report) != nil || report.Exit != 2 || report.Profile != "unsupported" || strings.Contains(string(data), "secret@example.test") {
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

func TestProvisioningProfileDefaultAndExplicit(t *testing.T) {
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	dir := t.TempDir()
	cert := filepath.Join(dir, "cert.pem")
	key := filepath.Join(dir, "key.pem")
	fixture := filepath.Join(dir, "fixture.json")
	if err := os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(server.TLS.Certificates[0].PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(key, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fixture, []byte(`{"reserved_hostname":"reserved.test","rate":{"requests":2,"reset_seconds":1}}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, explicit := range []bool{false, true} {
		name := "default"
		if explicit {
			name = "explicit"
		}
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "report.json")
			args := []string{"--base-url", server.URL + "/v1", "--contract-dir", "../../contract", "--ca", cert, "--cert", cert, "--key", key, "--fixtures", fixture, "--report", path}
			if explicit {
				args = append(args, "--profile", "provisioning")
			}
			var out, diagnostics bytes.Buffer
			// A missing manifest must reach discovery and fail without authorizing writes.
			if got := run(context.Background(), args, &out, &diagnostics); got != 1 {
				t.Fatalf("exit=%d diagnostics=%s", got, diagnostics.String())
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var report struct {
				Version string `json:"contract_version"`
				Profile string `json:"profile"`
				Exit    int    `json:"exit_code"`
				Writes  int    `json:"write_attempts"`
			}
			if err := json.Unmarshal(data, &report); err != nil {
				t.Fatal(err)
			}
			if report.Version != "0.1.0-draft.2" || report.Profile != "provisioning" || report.Exit != 1 || report.Writes != 0 {
				t.Fatalf("invalid report: %+v", report)
			}
			if !strings.Contains(out.String(), "profile provisioning:") || diagnostics.Len() != 0 {
				t.Fatalf("invalid output: %s %s", out.String(), diagnostics.String())
			}
		})
	}
}
