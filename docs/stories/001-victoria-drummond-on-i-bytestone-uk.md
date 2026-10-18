# 001 — Victoria Drummond on i.bytestone.uk

**Status:** in progress
**Roadmap:** #2

## Why

i.bytestone.uk is to hold a record and a life history for every person,
eventually twenty billion of them. Nothing exists yet, and the shape of a
page, a record and an ID is best settled on one real life rather than in
the abstract. Victoria Drummond is the first: the
`victoria-drummond-lecture` repo already holds a researched script, a
slide deck and the family's photographs, so her page can be rich from the
start and shows what the builder must carry.

## What changes

- New repo `life-weaver`, the builder, in the pattern of tartan-weaver:
  records in, static site out.
- Person IDs as integers written in Crockford base32 (`internal/pid`).
- Person records as YAML, one file per ID, loaded into a register that
  checks the family ties and derives children, siblings and the other side
  of each marriage (`internal/person`).
- A static site: index, a page per person with infobox, biography, family
  table, albums and documents; Markdown documents rendered as pages, the
  rest copied for download (`internal/site`).
- Records for Victoria (`0`), her parents (`1`, `2`) and her siblings
  (`3`, `4`, `5`), with the lecture script, slides (PDF, PowerPoint),
  notes and a family album.
- `task site` builds the lecture outputs in the sibling repo and then the
  site; `tp pages deploy` ships `site/` to the static host as site `i`.

## Acceptance

IDs:

| Number | URL form |
|---|---|
| 0 | `0` |
| 10 | `a` |
| 1000 | `z8` |
| 20 000 000 000 | `jm1fj00` |
| `JM1FJ00`, `jmlfjOO` | parse to 20 000 000 000 |
| `u`, `-1`, empty | rejected |

Family, from the records' `parents` and `marriages`:

| Record says | Page of | Shows |
|---|---|---|
| `0.parents: [1, 2]` | 0 | parents 1, 2 in that order |
| `0.parents: [1, 2]`, `3.parents: [1, 2]` | 0 | sibling 3; 3 shows sibling 0 |
| as above | 1 | children 3, 0 in birth order |
| `1.marriages: [{spouse: 2, date: 1890-04-30}]` | 1 and 2 | each other, married 1890 |
| a parent or spouse with no record | — | load fails naming the id |

Site, for a record at `0.yaml`:

| Record has | Output |
|---|---|
| any | `0/index.html`, linked from `index.html` |
| `resources: [{file: x.md}]` | `0/x/index.html`, rendered; linked as a web page |
| `resources: [{file: x.pdf}]` | `0/x.pdf`, byte-identical; linked as PDF |
| `albums: [{photos: [{file: p.jpg}]}]` | `0/p.jpg`; `<img>` with caption and credit |
| a file that does not exist | build fails naming it |

## Out of scope

- Hosting on anything but the shared static host; thumbnails; the HTML
  deck with its images; search; any interaction. All on the roadmap.
- Publishing pictures the lecture's `ATTRIBUTIONS.md` marks as not ours.

## Decisions

- Crockford base32 over base64: case-insensitive, no confusable glyphs, no
  file-name collisions on case-insensitive filesystems, for one extra
  character at 20 billion.
- Pure Go templates, not Hugo: one toolchain, and the same templates can
  back a server when static files stop making sense.
- Relatives get IDs and stub pages from day one so the family model is
  exercised by the demo.
- Marriage is recorded on one spouse's record and derived on the other,
  as children and siblings are derived from `parents`: one fact, one place.

## Done when

`task site` builds; `/0/` shows Victoria with the lecture and album, her
family linking both ways; `tp pages deploy` serves it at i.bytestone.uk.
