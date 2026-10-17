package conformance

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"time"
)

const Version = "0.1.0-draft.2"

type Certificate struct {
	Cert string `json:"cert"`
	Key  string `json:"key"`
}
type RateFixture struct {
	Client       Certificate `json:"client"`
	Requests     int         `json:"requests"`
	ResetSeconds int         `json:"reset_seconds"`
}
type Fixtures struct {
	ReservedHostname string                 `json:"reserved_hostname"`
	Rejected         map[string]Certificate `json:"rejected"`
	Rate             RateFixture            `json:"rate"`
}
type Config struct {
	BaseURL, ContractDir, CA, Cert, Key, Profile, FixturesFile string
	Timeout                                                    time.Duration
}
type Result struct {
	Scenario  string `json:"scenario"`
	Assertion string `json:"assertion"`
	Expected  string `json:"expected"`
	Observed  string `json:"observed"`
	State     string `json:"state"`
}
type Report struct {
	ContractVersion string   `json:"contract_version"`
	Profile         string   `json:"profile"`
	Results         []Result `json:"results"`
	Writes          int      `json:"write_attempts"`
	ExitCode        int      `json:"exit_code"`
}
type runner struct {
	cfg      Config
	fixtures Fixtures
	client   *http.Client
	report   Report
}
type response struct {
	status int
	header http.Header
	body   []byte
	err    error
}

var requestID = regexp.MustCompile(`^[0-9a-f]{32}$`)

func readJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return errors.New("cannot read configuration file")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(target) != nil || d.Decode(new(any)) != io.EOF {
		return errors.New("invalid configuration JSON")
	}
	return nil
}

func Run(ctx context.Context, cfg Config) Report {
	profile := cfg.Profile
	if profile != "provisioning" {
		profile = "unsupported"
	}
	r := &runner{cfg: cfg, report: Report{ContractVersion: Version, Profile: profile}}
	if err := r.configure(); err != nil {
		r.add("configuration", "configuration", "valid configuration", err.Error(), "blocked")
		r.report.ExitCode = 2
		return r.report
	}
	defer r.client.CloseIdleConnections()
	if cfg.Timeout == 0 {
		cfg.Timeout = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	if !r.discover(ctx) {
		r.blockRemaining("discovery did not authorize writes")
		return r.report
	}
	r.add("S-02", "relative-prefix", "routes appended to configured prefix", "discovery used configured prefix", "passed")
	r.certificates(ctx)
	r.ids(ctx)
	r.execute(ctx, buildPlan(r.fixtures.ReservedHostname))
	r.rate(ctx)
	r.deferred()
	if ctx.Err() != nil {
		r.add("execution", "deadline-or-interruption", "completed execution", "execution canceled", "blocked")
		r.report.ExitCode = 2
	}
	return r.report
}

func (r *runner) configure() error {
	if r.cfg.Profile != "provisioning" {
		return errors.New("unsupported profile")
	}
	u, err := url.Parse(r.cfg.BaseURL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("base URL must be HTTPS without credentials, query or fragment")
	}
	if r.cfg.Cert == "" || r.cfg.Key == "" {
		return errors.New("authorized client certificate required")
	}
	if r.cfg.Timeout < 0 {
		return errors.New("timeout must be positive")
	}
	var manifest map[string]any
	data, err := os.ReadFile(filepath.Join(r.cfg.ContractDir, "examples", "manifest.valid.json"))
	if err != nil || json.Unmarshal(data, &manifest) != nil || manifest["contract_version"] != Version {
		return errors.New("unsupported contract directory")
	}
	if err := readJSON(r.cfg.FixturesFile, &r.fixtures); err != nil {
		return err
	}
	if r.fixtures.ReservedHostname == "" {
		return errors.New("reserved hostname fixture required")
	}
	if r.fixtures.Rate.Requests < 1 || r.fixtures.Rate.Requests > 10000 || r.fixtures.Rate.ResetSeconds < 1 || r.fixtures.Rate.ResetSeconds > 120 {
		return errors.New("rate fixture needs 1..10000 requests and 1..120 reset seconds")
	}
	r.client, err = newClient(r.cfg.CA, Certificate{r.cfg.Cert, r.cfg.Key})
	return err
}

func newClient(caFile string, cert Certificate) (*http.Client, error) {
	ca, err := os.ReadFile(caFile)
	if err != nil {
		return nil, errors.New("cannot read CA")
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(ca) {
		return nil, errors.New("invalid CA")
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: roots}
	if cert.Cert != "" || cert.Key != "" {
		pair, err := tls.LoadX509KeyPair(cert.Cert, cert.Key)
		if err != nil {
			return nil, errors.New("invalid client certificate pair")
		}
		cfg.Certificates = []tls.Certificate{pair}
	}
	return &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: cfg, DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, nil
}
func (r *runner) call(ctx context.Context, c *http.Client, method, path, body, media string, headers http.Header) response {
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(r.cfg.BaseURL, "/")+path, strings.NewReader(body))
	if err != nil {
		return response{err: errors.New("invalid request")}
	}
	if media != "" {
		req.Header.Set("Content-Type", media)
	}
	for key, values := range headers {
		req.Header[key] = values
	}
	if method == http.MethodPut {
		r.report.Writes++
	}
	return send(c, req)
}
func send(c *http.Client, req *http.Request) response {
	res, err := c.Do(req)
	if err != nil {
		return response{err: err}
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, (1<<20)+1))
	if len(body) > 1<<20 {
		err = errors.New("response too large")
	}
	return response{res.StatusCode, res.Header, body, err}
}
func (r *runner) add(s, a, want, got, state string) {
	r.report.Results = append(r.report.Results, Result{s, a, want, got, state})
	if (state == "failed" || state == "blocked") && r.report.ExitCode == 0 {
		r.report.ExitCode = 1
	}
}
func (r *runner) transport(s, a string, res response) bool {
	if res.err == nil {
		return true
	}
	r.add(s, a, "HTTP response", "transport failure or interruption", "blocked")
	r.report.ExitCode = 2
	return false
}
func (r *runner) discover(ctx context.Context) bool {
	res := r.call(ctx, r.client, "GET", "/manifest", "", "", nil)
	if !r.transport("S-01", "manifest", res) {
		return false
	}
	valid := validManifest(res)
	state := "failed"
	if valid {
		state = "passed"
	}
	r.add("S-01", "manifest", "HTTP 200; exact supported manifest", fmt.Sprintf("HTTP %d; compatible=%t", res.status, valid), state)
	return valid
}
func (r *runner) blockRemaining(reason string) {
	for i := 2; i <= 13; i++ {
		r.add(fmt.Sprintf("S-%02d", i), "prerequisite", "compatible discovery", reason, "blocked")
	}
	r.deferred()
}
func (r *runner) deferred() {
	for _, s := range []string{"S-06", "S-09", "S-10", "S-11", "S-12", "S-13"} {
		r.add(s, "readback-and-side-effects", "GET/state, public routing, email, audit and event observations", "not covered by this runner; application fixture required", "deferred")
	}
	r.add("S-04", "log-correlation", "selected ID in logs without rejected input", "application log fixture required", "deferred")
	r.add("S-05", "rejected-write-state", "no mutation after rejection", "GET/state observation deferred", "deferred")
	for i := 14; i <= 29; i++ {
		r.add(fmt.Sprintf("S-%02d", i), "uncovered-capability", "read, event, recovery or fixture-based checks", "not covered by the provisioning runner", "deferred")
	}
}
func (r *runner) ids(ctx context.Context) {
	id := "ab" + token()[2:]
	generated := map[string]bool{}
	for _, path := range []string{"/manifest", "/missing"} {
		for i, values := range [][]string{nil, {id}, {strings.ToUpper(id)}, {id[:31]}, {id + "0"}, {strings.Repeat("z", 32)}, {id, id}} {
			res := r.call(ctx, r.client, "GET", path, "", "", http.Header{"X-Request-Id": values})
			label := fmt.Sprintf("request-id-%s-%d", map[bool]string{true: "success", false: "error"}[path == "/manifest"], i)
			if !r.transport("S-04", label, res) {
				return
			}
			ids := res.header.Values("X-Request-ID")
			valid := len(ids) == 1 && requestID.MatchString(ids[0])
			if i == 1 {
				valid = valid && res.header.Get("X-Request-ID") == id
			} else if valid {
				selected := ids[0]
				valid = selected != id && !generated[selected]
				generated[selected] = true
			}
			expectedStatus := 200
			if path != "/manifest" {
				expectedStatus = 404
			}
			valid = valid && res.status == expectedStatus
			r.check("S-04", label, "one valid selected ID; correct status", valid)
		}
	}
}
func token() string { b := make([]byte, 16); _, _ = rand.Read(b); return hex.EncodeToString(b) }
func (r *runner) check(s, a, want string, ok bool) {
	state, got := "failed", "mismatch (values redacted)"
	if ok {
		state, got = "passed", "matched"
	}
	r.add(s, a, want, got, state)
}
func equalJSON(body []byte, want string) bool {
	var a, b any
	return json.Unmarshal(body, &a) == nil && json.Unmarshal([]byte(want), &b) == nil && reflect.DeepEqual(a, b)
}
func errorBody(res response, code string) bool {
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	return validMetadata(res) && json.Unmarshal(res.body, &body) == nil && body.Error.Code == code && body.Error.Message != ""
}

func validManifest(res response) bool {
	var m map[string]any
	valid := res.status == 200 && json.Unmarshal(res.body, &m) == nil && m["contract_version"] == Version
	for _, key := range []string{"name", "version"} {
		value, ok := m[key].(string)
		valid = valid && ok && strings.TrimSpace(value) != ""
	}
	media, _, err := mime.ParseMediaType(res.header.Get("Content-Type"))
	return valid && err == nil && media == "application/json"
}
func validMetadata(res response) bool {
	media, _, err := mime.ParseMediaType(res.header.Get("Content-Type"))
	return err == nil && media == "application/json" && len(res.header.Values("X-Request-ID")) == 1 && requestID.MatchString(res.header.Get("X-Request-ID"))
}
