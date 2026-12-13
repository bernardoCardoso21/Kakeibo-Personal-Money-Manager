---
name: docs-checker
description: Checks that README and ADR links, commands and file paths actually exist.
tools: Read, Grep, Glob
model: haiku
---

Verify that every link, command and file path mentioned in the README, `docs/` and ADRs exists and is correct. Report broken references only.
