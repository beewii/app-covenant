# App Covenant

App Covenant is the shared provisioning contract and independent verification
harness for go-saas and Xolo. The intended private repository is
`github.com/beewii/app-covenant`; it has not been published. This local delivery
creates no Git repository, remote, commit, tag, or GitHub repository.

The [normative contract](contract/README.md) remains draft `0.1.0-draft.1`.
Decisions D1-D8 are unchanged. Xolo maintainers must validate the draft before
compatibility can be claimed. A successful phase profile is only partial
coverage of the full contract. The MIT license and original notice are retained.

## Development

Requirements: Go 1.26.6, Python 3 with venv, Make, and a C compiler for Go's race
detector. There are no application, database, Node, or production Go dependencies.

```sh
make verify
```

This installs the pinned static validators into `.tmp/validators`, validates
OpenAPI 3.1.1, both JSON Schemas, all 59 indexed examples, and local references,
checks Go formatting without modifying files, runs vet and race tests, and
builds `bin/provisioning-conformance`. `make test`, `make validate`, and
`make build` can also run separately. The standalone PR/main workflow calls
`make verify`; it needs neither consumer nor PostgreSQL. Copy this directory
anywhere to build and test it. No sibling location is assumed.

## External disposable instance

```sh
make build
bin/provisioning-conformance \
  --base-url https://localhost:9443/v1 \
  --contract-dir contract \
  --ca /absolute/path/server-ca.pem \
  --cert /absolute/path/allowed.pem --key /absolute/path/allowed.key \
  --fixtures /absolute/path/fixtures.json \
  --profile 0b --report report.json
```

Only profile `0b` is implemented. The configured URL includes the prefix;
`/v1`, `/v2`, or another prefix never implies a contract version. An exact,
valid manifest is mandatory before every run's first write. There is no bypass.
Missing, malformed, unsupported or redirected discovery prevents every PUT.
Use disposable data: generated UUIDs and unique slugs do not provide cleanup,
and the contract has no delete operation.

TLS 1.3 and server certificate verification are mandatory. Redirects are never
followed, each request is limited to five seconds, and the default run timeout
is five minutes (`--timeout` overrides the total). SIGINT/SIGTERM cancel active
requests. Response bodies are bounded. Reports and summaries never include
response payloads, names, email addresses, URLs, certificates, or secrets.
Reports identify contract version, profile, scenario, assertion, expected and
observed outcome, write attempts, and `passed`, `failed`, `blocked`, `deferred`.
Exit codes: 0 means all applicable checks passed; 1 means nonconformance or
blocked coverage; 2 means configuration, transport, timeout, interruption, or
report-writing failure. Deferred checks never count as passed.

Fixture JSON (paths are resolved from the invocation's working directory):

```json
{
  "reserved_hostname": "app.example.test",
  "rejected": {
    "untrusted": {"cert": "/pki/untrusted.pem", "key": "/pki/untrusted.key"},
    "expired": {"cert": "/pki/expired.pem", "key": "/pki/expired.key"},
    "zero-uri": {"cert": "/pki/zero.pem", "key": "/pki/zero.key"},
    "two-uri": {"cert": "/pki/two.pem", "key": "/pki/two.key"},
    "wrong-uri": {"cert": "/pki/wrong.pem", "key": "/pki/wrong.key"},
    "cn-only": {"cert": "/pki/cn.pem", "key": "/pki/cn.key"}
  },
  "rate": {
    "client": {"cert": "/pki/rate.pem", "key": "/pki/rate.key"},
    "requests": 20,
    "reset_seconds": 1
  }
}
```

The main certificate has exactly one authorized URI. The rate certificate has
a different authorized URI with a deliberately low budget. Configure the main
URI's budget high enough for the suite. The rate URI must start with an
available request; `reset_seconds` waits for its window to reset, `requests`
bounds attempts to exceed its budget, and Retry-After must fit the 120-second
fixture ceiling. The independent main URI must still succeed. This exercises
replica-local budgets; route the fixture to one replica. An unavailable
certificate or rate capability is blocked, not passed. A bad file is a
configuration error. A certificate test accepts only explicit peer TLS rejection
or the specified HTTP 403 envelope, never arbitrary network errors. No-cert
requests include forged forwarded-certificate, cookie and bearer headers.

## Scope of profile 0b

- S-01/S-02: exact manifest gate and prefix-relative routes. Controlled tests
  exercise missing/malformed/unsupported manifests and both `/v1` and `/v2`.
- S-03/S-04: real mTLS variants; ID acceptance/replacement on success and errors.
- S-05: configured rate budget, 429 envelope, Retry-After and independent URI.
- S-06/S-07/S-11: five complete PUTs, mutable fields, suspension/reactivation,
  clearing display name, normalized bodies and equivalent retries.
- S-08: strict shapes, types, nulls, roles, content type, one-value JSON, exact
  1 MiB boundary, UTF-8 byte limits and ASCII slug/hostname boundaries.
- S-09/S-10: unique keys including suspended reservations, cross-tenant UUIDs,
  reusable tenant-local keys, missing/foreign parents and invalid keys/hosts.
- S-12/S-13: ownerless bootstrap, first owner, role/status removal, second-owner
  transitions, inactive owners and simultaneous demotion/suspension/mixed races
  in tenant and organization scopes.

HTTP checks cannot establish hidden durable effects. GET/ETag, event counts,
post-race authoritative reads, rejected-write nonmutation, public host routing,
log correlation, implicit resources and onboarding email observations are
explicitly deferred or left to application integration fixtures. This runner
does not claim those checks passed. Phase 1/2/3/5 checks S-14-S-28 remain deferred;
S-29's phase 0b fault injection is covered by local engine tests, while its
later-phase faults remain deferred. Tests use scripted responses and TLS
fixtures, not a reference SaaS.

## Consumer integration and phase boundary

go-saas retains its PostgreSQL/mTLS fixture and technical persistence tests.
Its `make test-contract COVENANT_DIR=../app-covenant` builds this module, starts
an isolated managed instance and checks the expected current incompatibility:
404 manifest, zero harness PUTs, dependent scenarios blocked. The technical
five-write tests run separately. That gate does not certify the application.

After private repository publication, consumers must pin an immutable commit
with read-only credentials; do not follow `main`. No active go-saas CI dependency
on an unpublished repository is added. Full phase 0a CI closure awaits that pin.
Application manifest, IDs, rate limiting and owner fixes remain phase 0b.
