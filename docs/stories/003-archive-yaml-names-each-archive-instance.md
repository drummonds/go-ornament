# 003 — archive.yaml names each archive instance (#36)

**Status:** in progress
**Roadmap:** #36

## Why

There will be several instances of the archive: the real one on the NAS,
scratch copies, and a scale instance for large imports and performance
tests. Today the only thing that tells them apart is the `-archive` flag
or `BYTESTONE_ARCHIVE` in `.env`, so a test run pointed at production is
one typo away. An instance that names itself makes the guard a property
of the tree, not of the operator.

## What changes

- `archive.yaml` at the root of every archive instance: `name` and
  `purpose` (`production`, `scratch`, `scale`).
- Public package `archive`: `archive.Load(root)` reads the file into an
  `Instance`; `Instance.Bulk()` is the refusal a bulk writer calls before
  it starts. Public because bytestone-loader, the bulk writer, imports
  this module's `pid` and `person` already and must honour the refusal.
- `life-weaver build` and `serve` load the instance first and print its
  name and purpose on starting; a tree without the file is refused.
- `task archive:pull`, `push` and `diff` carry `archive.yaml` with the
  people tree; the mirror is production's copy and says so.
- The production instance on the NAS gets `archive.yaml`
  (`name: bytestone`, `purpose: production`).
- README and docs/archive.md: *Archive instance* and *Production* in the
  vocabulary, the file in the layout.

## Acceptance

`archive.Load(root)`:

| `archive.yaml` | Outcome |
|---|---|
| `name: bytestone`, `purpose: production` | `Instance{Name: "bytestone", Purpose: Production}` |
| `name: nas-copy`, `purpose: scratch` | `Purpose: Scratch` |
| `purpose: scale`, name present | `Purpose: Scale` |
| missing | error naming the root: the tree does not say what it is |
| `purpose` missing, or not one of the three | error naming the value |
| `name` missing or empty | error |

`Instance.Bulk()`:

| Purpose | Outcome |
|---|---|
| production | `ErrProduction`, naming the instance |
| scratch, scale | nil |

`life-weaver build` and `serve`:

| Tree | Outcome |
|---|---|
| has `archive.yaml` | starts; stdout names the instance and purpose |
| none | exits 1 with the loader's error; nothing built or served |

## Out of scope

- The synthetic generator and the scale ladder (their own item once the
  target N is chosen); nothing in this repo writes in bulk yet.
- A second NAS directory for a scale instance.
- `GET /version` reporting the instance.
- Fixtures under `testdata/` read through `person.Load` and `item.Open`
  directly, which do not look at the root, so they need no file.

## Decisions

A tree without `archive.yaml` is refused rather than assumed scratch: the
guard must not be defeatable by forgetting the file, and the mirror gets
its copy from `archive:pull`.

## Done when

- [x] tests express the acceptance table and pass
- [x] README, docs/archive.md and the Taskfile updated
- [ ] production and the mirror have their file
- [x] changelog fragment
- [ ] issue closed with a link to the release
