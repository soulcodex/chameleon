---
title: MCP definitions and credentials
description: Declare MCP intent without starting a server, and keep credential values out of the harness.
---

Chameleon manages MCP declarations and enablement. It does not start a server,
run Docker, authenticate OAuth or probe remote health. An adapter makes these
definitions available to your agent tool when you apply its configuration.
That tool may then start enabled servers or connect to them.

## Supported transports

| Transport         | Declaration                                                                      |
| ----------------- | -------------------------------------------------------------------------------- |
| `stdio`           | Command arguments, optional working directory within the harness and environment |
| `streamable-http` | Absolute HTTP(S) URL and optional authentication                                 |

Placement and transport are different: a local network service can use
Streamable HTTP. Legacy HTTP+SSE is not silently converted to a supported transport.

## Import a disabled definition

```sh
chameleon mcp add example --file ./example-mcp.yaml
```

The file is one server definition. Import copies validated intent into
`mcp.servers` in the manifest and preserves the input. New entries are disabled,
even when the imported declaration says `enabled: true`.

For example, `example-mcp.yaml` can contain:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/v0.1.0/schemas/mcp-server.schema.json
transport: stdio
enabled: false
command: [example-mcp, --stdio]
cwd: .
environment:
  LOG_LEVEL: { literal: info }
  EXAMPLE_TOKEN: { env: EXAMPLE_TOKEN }
```

The command is illustrative and does not identify an installed program.
Generated YAML files include a version-pinned schema modeline for editor support.

## Reference environment variables

Use structured references rather than storing credential values. This
manifest fragment uses an example endpoint:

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
          Authorization: { env: EXAMPLE_TOKEN, prefix: 'Bearer ' }
```

The adapter translates these references into the destination format. Resolved
values stay out of source, reports and receipts. Chameleon does not automatically
load `.env` or stored OAuth state.

## Enablement and validation

Use `chameleon mcp list`, `chameleon mcp enable` and `chameleon mcp disable` to manage
declared state. Changing that state does not connect a server.

Missing required environment names are errors for enabled entries and warnings
for disabled ones. Presence in Chameleon's validation environment does not
prove that a later process launched by your agent tool receives those variables.

Authentication mapping and transport support depend on the selected adapter.
Consult its [guide](/reference/adapters/) before applying the configuration.
Check validates structure and references, not connectivity or least privilege.
