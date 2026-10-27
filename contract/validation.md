# Validation

Run from the App Covenant root:

```sh
make validate  # Static contract checks
make verify    # Static checks, formatting, vet, race tests and build
```

Validators run in `.tmp/validators`, isolated from Go dependencies:
openapi-spec-validator 0.7.2, jsonschema 4.26.0 and PyYAML 6.0.3.

The validation script checks OpenAPI 3.1.1, the JSON Schema 2020-12 documents
of the draft and its extensions, all 83 indexed examples, local references and
JSON Pointers, Markdown links, and ASCII documentation. Format checks are enabled. Invalid fixtures must fail
as indexed; selected normalization and UTF-8 byte-limit examples are also checked.

Static validation does not prove runtime behavior. Use the `provisioning` runner for
HTTP checks and application fixtures for persistence, timestamps, logs,
routing and side effects. Cursor examples are illustrative, not usable tokens.
See [conformance](conformance.md) for scenario requirements and
[coverage boundaries](evolution.md) for the runner's scope.
