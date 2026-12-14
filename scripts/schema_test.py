"""Check both JSON Schema documents and the synthetic Revenue examples."""

import json
from pathlib import Path

from jsonschema import Draft202012Validator


def load(path):
    return json.loads(Path("tab", path).read_text(encoding="utf-8"))


def validator(name):
    schema = load(f"{name}.schema.json")
    Draft202012Validator.check_schema(schema)
    return Draft202012Validator(schema)


def reject(schema, data):
    if schema.is_valid(data):
        raise AssertionError("schema accepted invalid data")


manifest = load("revenue/plugin.json")
response = load("revenue/fixture.json")["response"]
layout = validator("manifest")
provider = validator("response")
layout.validate(manifest)
provider.validate(response)
reject(layout, dict(manifest, url="https://example.com"))
reject(layout, dict(manifest, version=2))
reject(layout, dict(manifest, name="<script>"))
reject(layout, dict(manifest, blocks=manifest["blocks"][:1]))
chart = next(b for b in manifest["blocks"] if b["type"] == "barChart")
reject(layout, dict(manifest, blocks=[dict(chart, columns=chart["columns"][::-1])]))
reject(provider, dict(response, metrics={"total": "0"}))
reject(provider, dict(response, tables={"daily": [["x", 1]] * 101}))
reject(provider, dict(response, tables={"daily": [["x", None]]}))
print("Manifest and response schema checks passed")
