---
name: tests-first
description: Write failing tests for one unit of work via the test-writer subagent, prove they fail, and commit them.
argument-hint: <unit>
disable-model-invocation: true
---

Unit: $ARGUMENTS

1. Launch the `test-writer` subagent for this unit, giving it the relevant spec sections.
2. Run the new tests and confirm they fail for the right reason.
3. Commit: `test: <unit>`.
4. Stop. Implementation is a separate commit (`feat:` / `fix:`).
