# App Covenant

App Covenant defines a shared provisioning API for applications in the Beewii
organization. It provides the normative contract and an independent HTTP
conformance runner, so applications can verify the same interface without
sharing implementation code.

Module: `github.com/beewii/app-covenant`. Contract: `0.1.0-draft.3`.
See the [contract](contract/README.md), [scenarios](contract/conformance.md),
and [coverage boundaries](contract/evolution.md). License: MIT.

## Build and verify

Requirements: Go 1.26.6 or later, Python 3 with venv, Make, and a C compiler.
The runner uses only the Go standard library; no application or database is
needed to build or test it.

```sh
make verify    # Contract validation, formatting, vet, race tests, build
make validate  # OpenAPI, JSON Schemas, 83 examples and local references
make test      # Controlled servers and fault injection
make build     # bin/provisioning-conformance
```

Python validators are pinned in `scripts/requirements.txt` and installed in
`.tmp/validators`. The standalone PR/main workflow runs `make verify`.

## Run against an instance

Use a disposable instance: the runner creates resources and has no delete API.

```sh
bin/provisioning-conformance \
  --base-url https://localhost:9443/v1 \
  --contract-dir contract \
  --ca /absolute/path/server-ca.pem \
  --cert /absolute/path/allowed.pem --key /absolute/path/allowed.key \
  --fixtures /absolute/path/fixtures.json \
  --profile provisioning --report report.json
```

The base URL includes the route prefix. A valid, supported manifest is required
before any PUT; there is no bypass. TLS 1.3 and certificate verification are
mandatory, redirects are refused, and requests time out after 5 seconds.
The run timeout defaults to 5 minutes (`--timeout`); SIGINT/SIGTERM cancel it.

## Fixtures

Paths are resolved from the invocation's working directory.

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
    "requests": 501,
    "reset_seconds": 15
  }
}
```

Both accepted certificates need exactly one authorized URI SAN, with different
URIs. This example assumes 500 requests per 15-second window for each URI.
Keep the main URI's budget large enough for the suite. The rate URI must have
an initial request available; `reset_seconds` waits before the burst and
`requests` must exceed its budget. Retry-After must be at most 120 seconds.
Route the run to one replica when budgets are process-local. Missing fixtures
block coverage; unreadable or invalid fixture files are configuration errors.

## Profile and results

`provisioning` is the default and only supported profile; other values are
rejected. S-01-S-13 cover discovery,
mTLS, request IDs, rate limits, all seven PUTs (including teams and team
memberships), normalization, strict bodies, limits, conflicts, tenant isolation,
team parents, bootstrap and concurrent last-owner checks.

Reports include version, profile, scenario, expected/observed outcome, write
attempts and `passed`, `failed`, `blocked`, `deferred` states. Diagnostics exclude
payloads, names, emails, URLs, certificates and secrets.

| Exit code | Meaning |
| --- | --- |
| 0 | All applicable assertions passed |
| 1 | Nonconformance or blocked coverage |
| 2 | Configuration, transport, timeout, interruption or report-writing error |

Deferred checks never count as passed. GET, ETag, event and webhook checks are
not implemented by this runner. Durable state, routing, email and log observations require
application fixtures; see [coverage limits](contract/conformance.md).

## Consumer integration

Consumers own their disposable instance, PKI, database setup and cleanup.
For the go-saas fixture, run from that application's directory:

```sh
make test-contract COVENANT_DIR=/absolute/path/app-covenant
```

This target requires exit code 0 and keeps `.tmp/contract-report.json`. It
validates the `provisioning` profile, not the full draft contract. Application
tests must cover durable state and capabilities outside the runner's scope.
Application extensions do not implicitly extend the common contract.

For CI, pin an immutable App Covenant commit and use read-only access to the
private repository. To integrate the renamed profile, publish the App Covenant
commit first, then update the consumer's pinned SHA and documentation to that
real commit and validate its conformance check. Local paired verification can
use the sibling checkout before publication. Do not track `main` automatically.
