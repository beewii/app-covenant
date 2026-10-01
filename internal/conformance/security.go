package conformance

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (r *runner) certificates(ctx context.Context) {
	variants := []string{"none", "untrusted", "expired", "zero-uri", "two-uri", "wrong-uri", "cn-only"}
	for _, variant := range variants {
		cert, ok := r.fixtures.Rejected[variant]
		if variant == "none" {
			cert = Certificate{}
			ok = true
		}
		if !ok {
			r.add("S-03", variant, "certificate rejection", "fixture unavailable", "blocked")
			continue
		}
		if variant != "none" && !r.certificateShape(variant, cert) {
			r.add("S-03", variant, "valid certificate variant", "invalid fixture shape or validity", "blocked")
			r.report.ExitCode = 2
			continue
		}
		client, err := newClient(r.cfg.CA, cert)
		if err != nil {
			r.add("S-03", variant, "valid fixture", err.Error(), "blocked")
			r.report.ExitCode = 2
			continue
		}
		res := r.call(ctx, client, "GET", "/manifest", "", "", http.Header{"X-Forwarded-Client-Cert": {"spoofed"}, "Authorization": {"Bearer spoofed"}, "Cookie": {"session=spoofed"}})
		client.CloseIdleConnections()
		// Only explicit TLS peer rejection counts, never timeout, EOF or DNS failure.
		rejected := false
		if res.err != nil {
			for _, alert := range []string{"bad certificate", "certificate required", "unknown certificate authority", "expired certificate", "handshake failure", "access denied"} {
				if strings.Contains(res.err.Error(), "remote error: tls: "+alert) {
					rejected = true
				}
			}
		}
		if res.err != nil && !rejected {
			r.transport("S-03", variant, res)
			continue
		}
		if res.err == nil {
			rejected = res.status == 403 && errorBody(res, "client_certificate_rejected") && requestID.MatchString(res.header.Get("X-Request-ID"))
		}
		r.check("S-03", variant, "TLS rejection or 403 client_certificate_rejected", rejected)
	}
}
func pause(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
func (r *runner) rate(ctx context.Context) {
	if r.report.ExitCode == 2 {
		r.add("S-05", "rate-budget", "completed execution", "execution stopped", "blocked")
		return
	}
	f := r.fixtures.Rate
	if f.Client.Cert == "" || f.Client.Key == "" {
		r.add("S-05", "rate-budget", "separate authorized rate fixture", "fixture unavailable", "blocked")
		return
	}
	client, err := newClient(r.cfg.CA, f.Client)
	if err != nil {
		r.add("S-05", "rate-fixture", "valid rate certificate", err.Error(), "blocked")
		r.report.ExitCode = 2
		return
	}
	defer client.CloseIdleConnections()
	// This URI has a dedicated low budget. The primary URI must retain enough
	// budget for the complete suite, including the independent-budget request.
	res := r.call(ctx, client, "GET", "/manifest", "", "", nil)
	if !r.transport("S-05", "rate-authorized", res) {
		return
	}
	if !validManifest(res) {
		r.check("S-05", "rate-authorized", "initial discovery is compatible", false)
		return
	}
	if !pause(ctx, time.Duration(f.ResetSeconds)*time.Second) {
		r.report.ExitCode = 2
		return
	}
	path := "/tenants/" + uuid()
	body := `{"slug":"rate-` + token() + `","name":"Fixture","status":"active"}`
	limited := false
	for range f.Requests {
		res = r.call(ctx, client, "PUT", path, body, "application/json", nil)
		if !r.transport("S-05", "budget-request", res) {
			return
		}
		if res.status == 429 {
			limited = true
			break
		}
		if res.status != 200 || !equalJSON(res.body, body) {
			r.check("S-05", "budget-request", "200 before budget exhaustion", false)
			return
		}
	}
	if !limited {
		r.check("S-05", "budget-exhaustion", "429 within configured request count", false)
		return
	}
	seconds, err := strconv.Atoi(res.header.Get("Retry-After"))
	valid := err == nil && seconds > 0 && seconds <= 120 && errorBody(res, "rate_limited") && requestID.MatchString(res.header.Get("X-Request-ID"))
	r.check("S-05", "retry-after", "429 rate_limited; positive bounded Retry-After", valid)
	independent := r.call(ctx, r.client, "GET", "/manifest", "", "", nil)
	if !r.transport("S-05", "independent-uri", independent) {
		return
	}
	r.check("S-05", "independent-uri", "second URI retains its own budget", validManifest(independent))
	if !valid {
		return
	}
	if !pause(ctx, time.Duration(seconds)*time.Second) {
		r.report.ExitCode = 2
		return
	}
	retry := r.call(ctx, client, "PUT", path, body, "application/json", nil)
	if !r.transport("S-05", "retry", retry) {
		return
	}
	r.check("S-05", "retry", "200 after Retry-After", retry.status == 200 && validMetadata(retry) && equalJSON(retry.body, body))
}

// Validate variant shape before attributing a TLS denial to that variant.
// Otherwise seven copies of a missing/unusable certificate could falsely
// appear to cover seven independent authorization checks.
func (r *runner) certificateShape(variant string, cert Certificate) bool {
	if cert.Cert == "" || cert.Key == "" {
		return false
	}
	pair, err := tls.LoadX509KeyPair(cert.Cert, cert.Key)
	if err != nil {
		return false
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return false
	}
	primary, err := tls.LoadX509KeyPair(r.cfg.Cert, r.cfg.Key)
	if err != nil {
		return false
	}
	allowed, err := x509.ParseCertificate(primary.Certificate[0])
	if err != nil || len(allowed.URIs) != 1 {
		return false
	}
	now := time.Now()
	uri := allowed.URIs[0].String()
	if leaf.NotBefore.After(now) {
		return false
	}
	if variant == "expired" {
		if !leaf.NotAfter.Before(now) {
			return false
		}
	} else if !leaf.NotAfter.After(now) {
		return false
	}
	switch variant {
	case "zero-uri":
		return len(leaf.URIs) == 0 && leaf.Subject.CommonName != uri
	case "cn-only":
		return len(leaf.URIs) == 0 && leaf.Subject.CommonName == uri
	case "two-uri":
		return len(leaf.URIs) == 2
	case "wrong-uri":
		return len(leaf.URIs) == 1 && leaf.URIs[0].String() != uri
	default:
		return len(leaf.URIs) == 1 && leaf.URIs[0].String() == uri
	}
}
