# 006 — The front page: a featured life, their tree, the count, search, and a kinship overlay (#76)

**Status:** in progress
**Roadmap:** towards #6 (a small tree), #10 (search) and #16 (kinship drawn in the browser, wasm)

## Why

The front page of i.bytestone.uk was a bare list of names. A visitor
should meet a life first: Victoria Drummond on production, with her
family round her, and see at a glance how many lives the archive holds
and how to find one. The archive's claim is that a story shared makes
people happier, and the page should say so. From the search, a visitor
asks how any person is connected to the featured life, and the browser
draws the chain of parents, children and spouses between them.

## Vocabulary

| Term | Meaning |
|---|---|
| Front page | The site's `/`: the featured life, their tree, the count, the slogan and the search |
| Featured life | The person the front page opens with: the best-recorded life, else the best-connected (decision table below) |
| Tree | The featured life's family drawn a generation a row: grandparents, parents, the person with siblings and spouses, children |
| Ties | The family links of everyone as the browser reads them (`kin.json`): name, years, parents, spouses as recorded |
| Kinship | The chain of ties between two people: the shortest path through parents, children and spouses |
| Overlay | The dialog on the front page that draws a kinship, by Go compiled to wasm |

## The featured life

| Records with a portrait and a bio | Choice |
|---|---|
| one or more | the one with the most kin (parents, spouses, siblings, children); the lowest id breaks a tie |
| none | the person with the most kin; the lowest id breaks a tie |

Production has Victoria Drummond (portrait, bio). A sandbox loaded from
GEDCOM has neither, so its best-connected person opens the page.

## The tree

A generation a row, each row omitted when empty. Cards link to the
person's page and show name and years.

| Row | Holds | In order |
|---|---|---|
| Grandparents | the parents of each parent | parent order, then each parent's parents as listed |
| Parents | `parents` | as listed |
| The person | the person (`self`) among their siblings (`sibling`), then spouses (`spouse`) | siblings and the person by birth, then spouses by marriage |
| Children | everyone with the person as a parent | by birth |

## The count, the slogan, search

The count is every record in the register, with thousands separators.
The slogan: *Every life is a story, and a story shared makes us happier.*
The search box is the page's Go (`kinship.wasm`) over the name shards,
story 007: as the visitor types, the matches are listed with years and
summary, and there is no list of everyone. Without wasm the page shows
the featured life and their tree, each card a link.

## Kinship overlay

Choosing a match opens the overlay, which loads `kin.json` once and asks
for the chain from that person to the featured life: each step the tie
the person before stands in to the next (*child of*, *parent of*,
*married to*), every person linked. The record has no gender, so the
ties are named plainly.

| From | To | Chain |
|---|---|---|
| Ada | Ada | *The featured life* |
| Malcolm | Ada | Malcolm; parent of Ada |
| Ada | Grace (her father's mother) | Ada; child of Malcolm; child of Grace |
| Hugh (her husband) | Ada | Hugh; married to Ada |
| Jean (her sister) | Ada | Jean; child of Malcolm; parent of Ada |
| Loner (no ties) | Ada | *No recorded tie* |

The chain is the shortest by number of ties; among chains equally
short, the one found first through parents, then spouses, then children,
each in id order.

## What the build publishes

| File | What |
|---|---|
| `index.html` | The front page |
| `kin.json` | Everyone's ties: `name` (the short form), `years`, `parents`, `spouses` as recorded on that side, by id |
| `names/<key>.json` | The name shards (story 007) |
| `kinship.wasm` | `cmd/kinship` over `internal/index` and `internal/kin`: 4.7 MB, 1.3 MB gzipped. `task build` compiles it after `life-weaver build`; it is not in the repository |
| `wasm_exec.js` | The Go toolchain's, copied beside the wasm by `task build` |

## Out of scope

- `kin.json` is the whole register's ties in one file: fine for thousands,
  not millions. Ties fetched per person as the chain is searched belong
  to #16.
- Gender, and so *mother of* rather than *parent of*: the record has none.
- A tree wider than a generation a row (cousins, in-laws): #6.

## Decisions

The wasm is compiled by `task build` rather than committed: a 1 MB binary
that changes with every edit and every toolchain is not for git, and the
build already needs the toolchain (`go run`). The cost is that
`life-weaver build` alone leaves the page without search; `task build`
is the documented command.

## Done when

- [x] tests express the acceptance tables and pass
- [x] README: vocabulary, usage
- [ ] roadmap ticked and stamped; changelog entry
- [ ] issue closed with a link to the release
