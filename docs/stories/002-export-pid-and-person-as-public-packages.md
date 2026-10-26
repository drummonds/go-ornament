# 002 — Export pid and person as public packages (#61)

**Status:** in progress
**Roadmap:** none — a fix for a consumer: bytestone-loader

## Why

bytestone-loader writes `person.yaml` records into a sandbox archive for
life-weaver to build. The id encoding and the record are life-weaver's
contract, but they live under `internal/`, so the loader carries copies
pinned to the README table. Two implementations of one format drift
silently; the builder is where the record is defined, so it should be the
one place.

## What changes

- `internal/pid` becomes `pid`, `internal/person` becomes `person`:
  importable as `git.bytestone.uk/hum3/life-weaver/pid` and `/person`.
  Nothing else in the API changes.
- The record's YAML tags gain `omitempty`, so a writer marshalling a
  `Person` emits only what is set, as the hand-written records do. Reading
  is unchanged.

## Acceptance

| Writer marshals | YAML |
|---|---|
| `Person{Name: "A"}` | `name: A` and nothing else |
| `Person{Name: "A", Born: Event{Date: "1894"}}` | `name`, then `born` with `date` alone |
| any record the register loads | marshals and loads back to the same record |

## Out of scope

- A shared `bytestone` module: two consumers do not earn one. When the
  register moves to Postgres (#7) and more things read it, revisit.
- Exporting `archive`, `item` or `site`.

## Decisions

none

## Done when

- [ ] tests express the acceptance table and pass
- [ ] README and CLAUDE.md name the packages
- [ ] changelog entry
