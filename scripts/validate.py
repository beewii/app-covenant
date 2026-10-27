"""Validate the portable contract, including unused local references."""
import json
import re
from pathlib import Path
from urllib.parse import unquote, urljoin, urlparse

import yaml
from jsonschema import Draft202012Validator, FormatChecker
from openapi_spec_validator import validate
from referencing import Registry, Resource

root = Path(__file__).resolve().parents[1] / "contract"


def local(uri):
    parsed = urlparse(uri)
    assert parsed.scheme in ("", "file"), "Nonlocal schema reference"
    path = Path(unquote(parsed.path)).resolve()
    assert path.is_relative_to(root), "Escaping reference"
    assert path.is_file(), "Missing local reference"
    return path, unquote(parsed.fragment)


def document(path):
    return yaml.safe_load(path.read_text())


def reference(uri):
    path, pointer = local(uri)
    value = document(path)
    if pointer:
        assert pointer.startswith("/"), "Unsupported pointer"
        for key in pointer[1:].split("/"):
            key = key.replace("~1", "/").replace("~0", "~")
            value = value[int(key)] if isinstance(value, list) else value[key]
    return value


def walk(value, base):
    if isinstance(value, dict):
        for key, child in value.items():
            if key in ("$ref", "externalValue"):
                reference(urljoin(base, child))
            walk(child, base)
    elif isinstance(value, list):
        for child in value:
            walk(child, base)


spec = root / "openapi.yaml"
validate(document(spec), base_uri=spec.as_uri())
registry = Registry(retrieve=lambda uri: Resource.from_contents(json.loads(local(uri)[0].read_text())))
for path in [*(root / "schemas").glob("*.json"), *(root / "extensions").glob("*.json")]:
    Draft202012Validator.check_schema(document(path))
for path in root.rglob("*"):
    if not path.is_file():
        continue
    text = path.read_text()
    # UTF-8 examples intentionally exercise multibyte input; documentation and
    # schema source punctuation remains ASCII (JSON examples may use escapes).
    if path.suffix in (".md", ".yaml"):
        assert text.isascii(), path.name
    if path.suffix in (".json", ".yaml"):
        walk(document(path), path.as_uri())
    if path.suffix == ".md":
        for link in re.findall(r"\]\(([^)]+)\)", text):
            if not urlparse(link).scheme and not link.startswith("#"):
                local(urljoin(path.as_uri(), link))
index = root / "examples/index.json"
fixtures = json.loads(index.read_text())["fixtures"]
assert len(fixtures) == 84
assert {f["file"] for f in fixtures} == {p.name for p in index.parent.glob("*.json") if p != index}
for fixture in fixtures:
    uri = urljoin(index.as_uri(), fixture["schema"])
    reference(uri)
    validator = Draft202012Validator({"$ref": uri}, registry=registry, format_checker=FormatChecker())
    data = json.loads((index.parent / fixture["file"]).read_text())
    assert validator.is_valid(data) == fixture["schema_valid"], fixture["file"]
    if "expected_representation" in fixture:
        normalized = {key: value.strip() for key, value in data.items()}
        for key in ("slug", "email"):
            if key in normalized:
                normalized[key] = normalized[key].lower()
        for key in ("display_name", "locale"):
            if normalized.get(key) == "":
                normalized.pop(key)
        assert normalized == fixture["expected_representation"], fixture["file"]
    if fixture["schema"].endswith("/MemberRequest") and "locale" in data:
        locale = data["locale"].strip() if isinstance(data["locale"], str) else None
        canonical = locale == "" or (locale is not None and re.fullmatch(r"[a-z]{2,3}(-[A-Z][a-z]{3})?(-([A-Z]{2}|[0-9]{3}))?", locale) is not None)
        assert canonical or not fixture["contract_valid"], fixture["file"]
    if fixture["file"] == "tenant-byte-limit.invalid.json":
        assert len(data["name"].encode()) == 202 and fixture["contract_valid"] is False
print("OpenAPI, JSON Schema, 84 examples and local references passed")
