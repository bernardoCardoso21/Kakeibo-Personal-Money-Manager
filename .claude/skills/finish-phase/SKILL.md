---
name: finish-phase
description: Close the current Kakeibo phase. Runs tests, lint and codegen drift check, runs the spec-reviewer, fills the Session log, sets status Done and commits.
disable-model-invocation: true
---

1. Run `make test lint`, then `make gen` and confirm `git diff` shows no drift in generated files.
2. Launch the `spec-reviewer` subagent on the phase diff; fix or log any gaps.
3. Tick completed checkboxes in `docs/KakeiboSPEC.md` and fill the phase's Session log (date, done, decisions, deviations, follow-ups).
4. Write ADRs in `docs/adr/` for significant decisions.
5. Set the phase to Done in the tracker with today's date in Last updated.
6. Commit: `chore(spec): complete phase N`.
7. Print a short handover summary. Do not start the next phase.
