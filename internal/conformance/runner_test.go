package conformance

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func testRunner(t *testing.T, h http.HandlerFunc) (*runner, *httptest.Server) {
	t.Helper()
	server := httptest.NewTLSServer(h)
	t.Cleanup(server.Close)
	r := &runner{cfg: Config{BaseURL: server.URL + "/v1", Profile: "provisioning"}, client: server.Client(), report: Report{ContractVersion: Version, Profile: "provisioning"}}
	r.client.Timeout = time.Second
	r.client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return r, server
}
func reply(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", strings.Repeat("a", 32))
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

const manifest = `{"name":"Controlled target","version":"test","contract_version":"0.1.0-draft.3"}`

func TestDiscoveryBlocksEveryWrite(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
	}{{"missing", "{}", 404}, {"malformed", "{", 200}, {"unknown", `{"name":"x","version":"x","contract_version":"future"}`, 200}, {"blank", `{"name":"","version":"x","contract_version":"0.1.0-draft.3"}`, 200}, {"trailing", manifest + "{}", 200}, {"redirect", "{}", 302}} {
		t.Run(tc.name, func(t *testing.T) {
			var writes atomic.Int32
			r, _ := testRunner(t, func(w http.ResponseWriter, req *http.Request) {
				if req.Method == "PUT" {
					writes.Add(1)
				}
				w.Header().Set("Location", "/other")
				reply(w, tc.status, tc.body)
			})
			if r.discover(context.Background()) {
				t.Fatal("invalid discovery accepted")
			}
			r.blockRemaining("incompatible")
			if writes.Load() != 0 || r.report.Writes != 0 || r.report.ExitCode != 1 {
				t.Fatal("invalid gated verdict")
			}
			for _, result := range r.report.Results {
				if result.Scenario != "S-01" && result.State != "blocked" && result.State != "deferred" {
					t.Fatal("false coverage")
				}
			}
		})
	}
}
func TestPrefixIndependentDiscovery(t *testing.T) {
	for _, prefix := range []string{"/v1", "/v2", "/nested/v2"} {
		t.Run(prefix, func(t *testing.T) {
			r, s := testRunner(t, func(w http.ResponseWriter, req *http.Request) {
				if req.URL.Path != prefix+"/manifest" {
					t.Error("wrong prefix")
				}
				reply(w, 200, manifest)
			})
			r.cfg.BaseURL = s.URL + prefix
			if !r.discover(context.Background()) {
				t.Fatal("compatible discovery rejected")
			}
		})
	}
}
func TestExecutionDetectsFaults(t *testing.T) {
	for _, fault := range []string{"none", "wrong-status", "missing-validation", "bad-normalization", "bad-envelope", "bad-request-id", "both-race-writes-succeed"} {
		t.Run(fault, func(t *testing.T) {
			plan := buildPlan("reserved.example.test")
			var mu sync.Mutex
			index := 0
			raceSecond := false
			r, _ := testRunner(t, func(w http.ResponseWriter, req *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				if index >= len(plan) {
					t.Error("extra request")
					reply(w, 500, "{}")
					return
				}
				s := plan[index]
				body, _ := io.ReadAll(req.Body)
				status, want := s.status, s.want
				if s.race != nil {
					if !raceSecond {
						status = 200
						want = string(body)
						raceSecond = true
					} else {
						status = 409
						want = `{"error":{"code":"last_owner","message":"Rejected"}}`
						raceSecond = false
						index++
					}
					if fault == "both-race-writes-succeed" {
						status = 200
						want = string(body)
					}
				} else {
					index++
					if s.code != "" {
						want = fmt.Sprintf(`{"error":{"code":%q,"message":"Rejected"}}`, s.code)
					}
				}
				if fault == "wrong-status" && status == 200 {
					status = 201
				}
				if fault == "missing-validation" && s.scenario == "S-08" {
					status = 200
					want = "{}"
				}
				if fault == "bad-normalization" && s.scenario == "S-07" {
					want = string(body)
				}
				if fault == "bad-envelope" && status >= 400 {
					want = `{"error":{"code":"other","message":"secret@example.test"}}`
				}
				if fault == "bad-request-id" {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(status)
					_, _ = io.WriteString(w, want)
					return
				}
				reply(w, status, want)
			})
			r.execute(context.Background(), plan)
			if fault == "none" && r.report.ExitCode != 0 {
				for _, v := range r.report.Results {
					if v.State != "passed" {
						t.Error(v)
					}
				}
			}
			if fault != "none" && r.report.ExitCode != 1 {
				t.Fatal("fault not detected", fault, r.report.ExitCode)
			}
			data, _ := json.Marshal(r.report)
			if strings.Contains(string(data), "secret@example.test") || strings.Contains(string(data), "Fixture") {
				t.Fatal("payload leaked")
			}
		})
	}
}
func TestDeadlineCancellationAndRedirect(t *testing.T) {
	for _, mode := range []string{"timeout", "interruption", "redirect"} {
		t.Run(mode, func(t *testing.T) {
			var redirects atomic.Int32
			r, _ := testRunner(t, func(w http.ResponseWriter, req *http.Request) {
				if req.URL.Path == "/other" {
					redirects.Add(1)
				}
				if mode == "redirect" {
					w.Header().Set("Location", "/other")
					reply(w, 302, "{}")
					return
				}
				<-req.Context().Done()
			})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			r.client.Timeout = 20 * time.Millisecond
			if mode == "interruption" {
				cancel()
			}
			if r.discover(ctx) {
				t.Fatal("unexpected discovery success")
			}
			want := 2
			if mode == "redirect" {
				want = 1
			}
			if r.report.ExitCode != want || redirects.Load() != 0 {
				t.Fatal("wrong verdict or followed redirect")
			}
		})
	}
}
func TestRequestIDFaults(t *testing.T) {
	for _, broken := range []bool{false, true} {
		t.Run(fmt.Sprint(broken), func(t *testing.T) {
			r, _ := testRunner(t, func(w http.ResponseWriter, req *http.Request) {
				id := token()
				values := req.Header.Values("X-Request-ID")
				if len(values) == 1 && requestID.MatchString(values[0]) {
					id = values[0]
				}
				if broken {
					id = "BAD"
				}
				w.Header().Set("X-Request-ID", id)
				if strings.HasSuffix(req.URL.Path, "/missing") {
					w.WriteHeader(404)
				}
				_, _ = io.WriteString(w, "{}")
			})
			r.ids(context.Background())
			if (r.report.ExitCode != 0) != broken {
				t.Fatal("ID fault verdict")
			}
		})
	}
}

func TestRealTLSCertificateVariants(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test CA"}, IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour)}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	ca, _ = x509.ParseCertificate(caDER)
	caPath := filepath.Join(dir, "ca.pem")
	if err := os.WriteFile(caPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}), 0600); err != nil {
		t.Fatal(err)
	}
	uri, _ := url.Parse("spiffe://fixture/allowed")
	other, _ := url.Parse("spiffe://fixture/rejected")
	certs := map[string]Certificate{}
	for i, name := range []string{"allowed", "untrusted", "expired", "zero-uri", "two-uri", "wrong-uri", "cn-only"} {
		key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		leaf := &x509.Certificate{SerialNumber: big.NewInt(int64(i + 2)), Subject: pkix.Name{CommonName: uri.String()}, URIs: []*url.URL{uri}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
		switch name {
		case "expired":
			leaf.NotAfter = now.Add(-time.Minute)
		case "zero-uri", "cn-only":
			leaf.URIs = nil
			if name == "zero-uri" {
				leaf.Subject.CommonName = "Unrelated"
			}
		case "two-uri":
			leaf.URIs = []*url.URL{uri, other}
		case "wrong-uri":
			leaf.URIs = []*url.URL{other}
		}
		signingKey := caKey
		if name == "untrusted" {
			signingKey, _ = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		}
		parent := *ca
		parent.PublicKey = &signingKey.PublicKey
		der, e := x509.CreateCertificate(rand.Reader, leaf, &parent, &key.PublicKey, signingKey)
		if e != nil {
			t.Fatal(e)
		}
		keyDER, _ := x509.MarshalECPrivateKey(key)
		pair := Certificate{filepath.Join(dir, name+".pem"), filepath.Join(dir, name+".key")}
		if err := os.WriteFile(pair.Cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(pair.Key, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0600); err != nil {
			t.Fatal(err)
		}
		certs[name] = pair
	}
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) { reply(w, 200, manifest) }))
	s.Config.ErrorLog = log.New(io.Discard, "", 0)
	s.TLS = &tls.Config{MinVersion: tls.VersionTLS13, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: roots, VerifyConnection: func(state tls.ConnectionState) error {
		leaf := state.PeerCertificates[0]
		if len(leaf.URIs) != 1 || leaf.URIs[0].String() != uri.String() {
			return fmt.Errorf("URI rejected")
		}
		return nil
	}}
	s.StartTLS()
	defer s.Close()
	// Trust the controlled server certificate independently of the client CA.
	serverCA := filepath.Join(dir, "server-ca.pem")
	if err := os.WriteFile(serverCA, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	c, e := newClient(serverCA, certs["allowed"])
	if e != nil {
		t.Fatal(e)
	}
	defer c.CloseIdleConnections()
	r := &runner{cfg: Config{BaseURL: s.URL, CA: serverCA, Cert: certs["allowed"].Cert, Key: certs["allowed"].Key}, client: c, fixtures: Fixtures{Rejected: certs}}
	if !r.discover(context.Background()) {
		t.Fatal("authorized certificate rejected")
	}
	r.certificates(context.Background())
	if r.report.ExitCode != 0 {
		t.Fatalf("certificate checks: %+v", r.report.Results)
	}
	// Untrusted server certificates must never be accepted.
	bad, e := newClient(caPath, certs["allowed"])
	if e != nil {
		t.Fatal(e)
	}
	defer bad.CloseIdleConnections()
	if r.call(context.Background(), bad, "GET", "/manifest", "", "", nil).err == nil {
		t.Fatal("untrusted server accepted")
	}
}
func TestUnsupportedProfile(t *testing.T) {
	report := Run(context.Background(), Config{Profile: "secret@example.test"})
	if report.ExitCode != 2 || report.Writes != 0 || report.Profile != "unsupported" {
		t.Fatal("unsupported profile accepted")
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "secret@example.test") {
		t.Fatal("unsupported profile leaked")
	}
}

func serverFiles(t *testing.T, s *httptest.Server) (string, Certificate) {
	t.Helper()
	dir := t.TempDir()
	cert := filepath.Join(dir, "cert.pem")
	key := filepath.Join(dir, "key.pem")
	if err := os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(s.TLS.Certificates[0].PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(key, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	return cert, Certificate{cert, key}
}
func TestRunGatesWritesAndReportsTransportFailure(t *testing.T) {
	for _, mode := range []string{"missing", "unsupported", "timeout", "canceled"} {
		t.Run(mode, func(t *testing.T) {
			var writes atomic.Int32
			_, s := testRunner(t, func(w http.ResponseWriter, req *http.Request) {
				if req.Method == "PUT" {
					writes.Add(1)
				}
				if mode == "timeout" || mode == "canceled" {
					<-req.Context().Done()
					return
				}
				body := manifest
				status := 404
				if mode == "unsupported" {
					status = 200
					body = strings.Replace(body, Version, "future", 1)
				}
				reply(w, status, body)
			})
			ca, pair := serverFiles(t, s)
			fixture := filepath.Join(t.TempDir(), "fixture.json")
			if err := os.WriteFile(fixture, []byte(`{"reserved_hostname":"reserved.test","rate":{"requests":2,"reset_seconds":1}}`), 0600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if mode == "canceled" {
				cancel()
			}
			report := Run(ctx, Config{BaseURL: s.URL + "/v2", CA: ca, Cert: pair.Cert, Key: pair.Key, ContractDir: "../../contract", FixturesFile: fixture, Profile: "provisioning", Timeout: 20 * time.Millisecond})
			want := 1
			if mode == "timeout" || mode == "canceled" {
				want = 2
			}
			if report.ExitCode != want || report.Writes != 0 || writes.Load() != 0 {
				t.Fatalf("invalid gate report: %+v", report)
			}
		})
	}
}
func TestRateLimitFaults(t *testing.T) {
	for _, fault := range []string{"none", "no-limit", "invalid-retry", "shared-budget", "retry-refused"} {
		t.Run(fault, func(t *testing.T) {
			var count atomic.Int32
			r, s := testRunner(t, func(w http.ResponseWriter, req *http.Request) {
				n := count.Add(1)
				body, _ := io.ReadAll(req.Body)
				status := 200
				out := string(body)
				if req.Method == "GET" {
					out = manifest
				}
				if n == 2 && fault != "no-limit" || n == 3 && fault == "shared-budget" || n == 4 && fault == "retry-refused" {
					status = 429
					out = `{"error":{"code":"rate_limited","message":"Wait"}}`
					w.Header().Set("Retry-After", "1")
					if fault == "invalid-retry" {
						w.Header().Set("Retry-After", "0")
					}
				}
				reply(w, status, out)
			})
			ca, pair := serverFiles(t, s)
			r.cfg.CA = ca
			r.fixtures.Rate = RateFixture{Client: pair, Requests: 1, ResetSeconds: 1}
			r.rate(context.Background())
			want := 1
			if fault == "none" {
				want = 0
			}
			if r.report.ExitCode != want {
				t.Fatalf("rate fault %s: %+v", fault, r.report)
			}
		})
	}
}

func TestMissingParentFixturesDoNotAlsoConflictWithExistingKeys(t *testing.T) {
	seen := map[string]bool{}
	checked := 0
	for _, step := range buildPlan("reserved.example.test") {
		key := step.path[strings.LastIndex(step.path, "/")+1:]
		key, err := url.PathUnescape(key)
		if err != nil {
			t.Fatal(err)
		}
		key = strings.ToLower(strings.TrimSpace(key))
		if strings.HasPrefix(step.label, "missing-tenant-parent-") {
			checked++
			if seen[key] {
				t.Fatalf("missing-parent fixture reuses an existing resource key: %s", step.label)
			}
		}
		seen[key] = true
	}
	if checked != 3 {
		t.Fatal("missing parent fixture family")
	}
}

func TestPlanCoversTeamFamilies(t *testing.T) {
	counts := map[string]int{}
	for _, step := range buildPlan("reserved.example.test") {
		i := strings.Index(step.path, "/teams/")
		if i < 0 {
			continue
		}
		family := "team"
		if strings.Contains(step.path[i:], "/members/") {
			family = "team_membership"
		}
		counts[family+":"+step.scenario+":"+step.code]++
	}
	for key, minimum := range map[string]int{
		"team:S-06:": 4, "team_membership:S-06:": 4, "team:S-07:": 1, "team_membership:S-07:": 1, "team:S-11:": 2, "team_membership:S-11:": 2,
		"team:S-08:invalid_representation": 2, "team_membership:S-08:invalid_json": 1,
		"team:S-09:conflict": 4, "team:S-10:parent_not_found": 2,
		"team_membership:S-10:parent_not_found": 4, "team_membership:S-10:": 1,
	} {
		if counts[key] < minimum {
			t.Errorf("%s: got %d steps, want at least %d", key, counts[key], minimum)
		}
	}
	for key := range counts {
		if strings.HasSuffix(key, ":last_owner") {
			t.Errorf("teams have no owner rule: %s", key)
		}
	}
}

func TestPlanCoversMemberLocale(t *testing.T) {
	var set, cleared, trimmed, rejected int
	for _, step := range buildPlan("reserved.example.test") {
		if !strings.Contains(step.path, "/members/") || strings.Contains(step.path, "/organizations/") {
			continue
		}
		switch {
		case step.scenario == "S-06" && strings.Contains(step.body, `"locale"`) && step.want == step.body:
			set++
		case step.label == "clear-locale" && !strings.Contains(step.want, `"locale"`):
			cleared++
		case step.scenario == "S-07" && strings.Contains(step.label, "locale"):
			trimmed++
		case step.code == "invalid_representation" && strings.Contains(step.label, "locale"):
			rejected++
		}
	}
	if set < 3 || cleared != 1 || trimmed != 2 || rejected < 10 {
		t.Fatalf("set=%d cleared=%d trimmed=%d rejected=%d", set, cleared, trimmed, rejected)
	}
}
