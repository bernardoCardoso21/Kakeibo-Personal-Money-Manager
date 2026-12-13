# ADR-0001: Record architecture decisions

- Status: Accepted
- Date: 2026-12-13

## Context

The project is built in phases, each in a fresh Claude Code session. Decisions made in one session must be visible to later ones and to portfolio reviewers.

## Decision

Significant decisions are recorded as short ADRs in `docs/adr/`, numbered sequentially (`NNNN-title.md`) with Status, Context, Decision and Consequences. Each phase's Session log links the ADRs it produced.

## Consequences

Decisions are discoverable and reviewable in git history. Writing an ADR is part of closing a phase.
