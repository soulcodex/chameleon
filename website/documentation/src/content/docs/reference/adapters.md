---
title: Adapter capabilities
description: Understand how adapters map a portable harness to an agent tool’s configuration.
sidebar:
  label: Overview
---

Adapters translate portable guidance, agent prompts, skills and MCP declarations
into the configuration an agent tool understands. Each adapter declares the
concepts it supports and reports mappings it cannot represent.

## Choose an adapter

Use the guide for the tool you want to configure:

| Adapter  | Guide                                                                    |
| -------- | ------------------------------------------------------------------------ |
| OpenCode | [Configuration, resource mappings and apply behavior](/guides/opencode/) |

Each guide explains which resources the adapter supports, where it writes files
and how it preserves unrelated settings. The harness keeps portable rules,
prompts, MCP definitions and skills separate from tool-specific configuration.

## Unsupported semantics are explicit

An adapter reports unsupported transport, policy or metadata mappings
instead of silently dropping them or coercing them into another protocol.
Legacy SSE is not guessed to be Streamable HTTP.

Portable prompt content does not choose a tool's model, mode or permission
policy. Those choices belong to adapter settings or the tool's defaults. Extra
provenance remains in the source when it cannot be represented in the
destination format.

## Configuration and runtime differ

Checking a selected adapter destination is read-only. It does not start the
agent tool, test connections or inspect stored OAuth credentials. A successful
check cannot prove which configuration will take precedence at runtime when
the tool also loads project or system policy.

Explicit apply changes the selected destination. The agent tool may then load
that configuration and start enabled MCPs or connect to them. Review the
adapter's guide before applying changes.
