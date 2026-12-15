# MCP declarations and schema composition

## Portable registry

mcp.servers stays a root manifest map keyed by portable server ID. A standalone
file supplied to mcp add is one server object, not another live registry. Import
copies validated intent into the sole manifest and preserves the input file.
Commands manage declarations/enablement, never process/container lifecycle,
connections, OAuth login or remote health checks.

Common enabled is boolean, default false. Add always disables a new server even
if the imported file says enabled:true. Two supported transport shapes:

| Transport | Required | Optional |
| --- | --- | --- |
| stdio | Nonempty command argv | Harness-relative contained cwd, environment |
| streamable-http | Absolute HTTP(S) URL, no userinfo | Nonsecret headers, auth |

No shell/home expansion, guessed legacy-SSE conversion or transport/protocol
version conflation. Warn on non-loopback plain HTTP without claiming
reachability. Values are either {env:NAME,prefix:optional-string} or explicitly
nonsecret {literal:string}. Env names match `[A-Za-z_][A-Za-z0-9_]*`. Known
credential headers must use EnvRef in auth.headers, not literal/nonsecret-header
smuggling. This is a bounded field contract, not universal secret scanning.
Never print values or load .env/stored OAuth state. Enabled missing required
names are errors, disabled missing names warnings. Presence does not prove a
future OpenCode process gets those variables.

Remote auth modes: absent/oauth preserves native OAuth defaults, headers maps to
explicit EnvRefs and oauth:false, explicitly selected none maps to oauth:false
without auth headers. Never silently disable OAuth or merge unsupported provider
auth fields. Declaration enablement itself makes no runtime connection, --apply
can cause OpenCode to start/connect enabled servers.

## MCP schema composition

The canonical $defs.mcp_server object has common properties at its top level,
then oneOf for disjoint transport shapes. The standalone schema is a thin $ref
to that same definition, not copied rules. Illustrative draft 2020-12 fragment:

```json
{
  "type": "object",
  "properties": {
    "transport": {"enum": ["stdio", "streamable-http"]},
    "enabled": {"type": "boolean", "default": false}
  },
  "required": ["transport"],
  "oneOf": [
    {
      "properties": {
        "transport": {"const": "stdio"},
        "command": {"$ref": "#/$defs/argv"},
        "cwd": {"$ref": "#/$defs/harness_relative_path"},
        "environment": {"$ref": "#/$defs/environment"}
      },
      "required": ["command"]
    },
    {
      "properties": {
        "transport": {"const": "streamable-http"},
        "url": {"$ref": "#/$defs/http_url"},
        "headers": {"$ref": "#/$defs/nonsecret_headers"},
        "auth": {"$ref": "#/$defs/remote_auth"}
      },
      "required": ["url"]
    }
  ],
  "unevaluatedProperties": false
}
```

All referenced definitions belong to the same canonical suite, this excerpt is
not a standalone shipped schema. Shared fields are defined once. The required
transport and branch const values make exactly one alternative eligible.
Place unevaluatedProperties:false at the composed object boundary, not
additionalProperties:false in a base that cannot see variant fields. Otherwise
valid command/url fields can be rejected. Mixed transport-only fields, unknown
transports/properties and missing branch requirements must fail validation.
Nested objects enforce their own known-key/EnvRef contracts.

Native meta-schema/reference checks prove static structure. Public MCP import/
check cases prove valid stdio/HTTP, missing/mixed fields and unsafe credential
shapes are accepted/refused through the same embedded constraints without
writes, secret-bearing output, network schema loading or server execution. Reuse
those cases between manifest and standalone entrypoints, no keyword-mirroring
suite.

## Examples

A complete standalone declaration has a pinned schema header:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/v0.1.0/schemas/mcp-server.schema.json
transport: stdio
enabled: false
command: [example-mcp, --stdio]
cwd: .
environment:
  LOG_LEVEL: {literal: info}
  EXAMPLE_TOKEN: {env: EXAMPLE_TOKEN}
```

The manifest can contain this fragment under its own schema, not the standalone
server schema:

```yaml
mcp:
  servers:
    remote-example:
      transport: streamable-http
      enabled: false
      url: https://example.invalid/mcp
      auth:
        mode: headers
        headers:
          Authorization: {env: EXAMPLE_TOKEN, prefix: "Bearer "}
```

These are synthetic accepted-contract examples. Published schema refs and
actual generated/editor/CLI consumer evidence remain owning-slice gates.
