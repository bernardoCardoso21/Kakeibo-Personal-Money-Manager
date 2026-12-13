---
name: start-phase
description: Start the next unfinished phase of the Kakeibo spec. Reads the spec and CLAUDE.md, marks the phase In progress, commits, and proposes a plan.
disable-model-invocation: true
---

1. Read `docs/KakeiboSPEC.md` and `CLAUDE.md`.
2. In the Progress Tracker (§1), find the first phase that is not Done. Work on that phase only.
3. Set its status to In progress and commit: `chore(spec): start phase N`.
4. Print the phase's Tasks and Acceptance criteria.
5. Propose a plan and wait for approval. Do not edit code yourself in this skill.
