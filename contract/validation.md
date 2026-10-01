# Static validation

Static validation checks this document bundle, not the running application.
Run `make verify` at the App Covenant root for automated static validation,
Go checks, controlled-target tests, and compilation. Consumer CI pinning awaits
publication of the private repository.
Validators are temporary development tools, not application dependencies.

From this directory, create an isolated environment outside the repository:

```sh
python3 -m venv /tmp/provisioning-contract-validation
/tmp/provisioning-contract-validation/bin/pip install \
  openapi-spec-validator==0.7.2 jsonschema==4.26.0 PyYAML==6.0.3
/tmp/provisioning-contract-validation/bin/openapi-spec-validator openapi.yaml
```

The OpenAPI validator checks the 3.1 document and resolves its relative schema
references. For JSON Schema, enable format checks for event URI and timestamp
attributes. Resolve the fixture index's schema pointers relative to the index,
and compare each result to `schema_valid`, including intentional failures:

```sh
/tmp/provisioning-contract-validation/bin/python - <<'PY'
import json
from pathlib import Path
from urllib.parse import unquote, urljoin, urlparse
from jsonschema import Draft202012Validator, FormatChecker
from referencing import Registry, Resource

root = Path.cwd().resolve()

def retrieve(uri):
    path = Path(unquote(urlparse(uri).path))
    assert path.is_relative_to(root), uri
    return Resource.from_contents(json.loads(path.read_text()))

registry = Registry(retrieve=retrieve)
for path in (root / 'schemas').glob('*.json'):
    Draft202012Validator.check_schema(json.loads(path.read_text()))

index = root / 'examples/index.json'
fixtures = json.loads(index.read_text())['fixtures']
for fixture in fixtures:
    uri = urljoin(index.as_uri(), fixture['schema'])
    validator = Draft202012Validator(
        {'$ref': uri}, registry=registry, format_checker=FormatChecker())
    data = json.loads((index.parent / fixture['file']).read_text())
    assert validator.is_valid(data) == fixture['schema_valid'], fixture['file']
    if 'expected_representation' in fixture:
        normalized = {k: v.strip() for k, v in data.items()}
        for key in ('slug', 'email'):
            if key in normalized:
                normalized[key] = normalized[key].lower()
        if normalized.get('display_name') == '':
            normalized.pop('display_name')
        assert normalized == fixture['expected_representation'], fixture['file']
    if fixture['file'] == 'tenant-byte-limit.invalid.json':
        assert len(data['name'].encode('utf-8')) == 202
        assert fixture['contract_valid'] is False
print(f'{len(fixtures)} fixture expectations passed')
PY
```

The normalization check above only exercises these fixtures' selected inputs;
it is not a replacement implementation of the Go normalization rules. In
particular, cross-language Unicode tables and byte constraints need semantic
boundary tests in S-07/S-08. `contract_valid` also describes semantic rejection
where a loose, pre-normalization request schema intentionally accepts the shape.
Cursor example strings are illustrative opaque values, not tokens that can be
sent to a server. Resource fixtures assume their documented parents and unique
keys are available.

Also inspect every `$ref`, including unused definitions, for a resolvable local
file and JSON Pointer; no schema reference may escape this directory. Check
local Markdown links and ASCII encoding. Review examples against the normative
prose: schema validation alone cannot test hostname reservation, normalization,
byte lengths, uniqueness, owner counts, mTLS, ETag atomicity, pagination,
publication horizons, or convergence. The scenarios in conformance.md provide
those future runtime oracles.

## Verification record, 2026-10-01

- OpenAPI 3.1.1 validation passed with openapi-spec-validator 0.7.2.
- Both JSON Schema 2020-12 documents passed meta-schema validation. All 59
  indexed valid/invalid fixtures were checked with jsonschema 4.26.0 and format
  checks; all 28 OpenAPI example links resolve locally.
- All schema/OpenAPI references, local documentation links, normalization
  fixtures, the multibyte example, and ASCII file content were checked locally.
- Repository assets, templ generation, formatting, and vet completed through
  `make verify`. No generated-file diff resulted.
- `make verify` stopped at the existing Staticcheck v0.7.0 panic:
  `unexpected expr: *ast.KeyValueExpr`. It therefore did not complete as a gate.
- `make architecture test build-server`, `make test-integration`, and
  `make vuln` passed separately. Integration used the isolated PostgreSQL
  Docker service; vulnerability checking reported no vulnerabilities.

The record above describes the original documentation-only delivery. The root
README describes the extracted harness. No runtime conformance claim is made
for go-saas or Xolo; application changes and Xolo verification remain pending.
