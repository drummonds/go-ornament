# 005 — Page items: a file received from elsewhere is an item of its own (#72)

**Status:** in progress
**Roadmap:** none — companion to bytestone-scan story 102 (#102)

## Why

Not every print reaches the scanner: a relative copies one on an office
machine and emails the page, or photographs it with a phone. The page as
sent is the original and the evidence, and may hold several prints. It is
kept once, as an item of its own; each print on it is a photo cut from
it, exactly as a print is cut from a bed scan. A later scan of the print
the copy was made from supersedes the copy, and the archive shows the
scan where it would have shown the copy.

## Vocabulary

| Term | Meaning |
|---|---|
| Kind | What an item is: a *photo* (a print scanned here, `photo.yaml`) or a *page* (`page.yaml`). The receipt names it |
| Page | A file received from elsewhere, kept unaltered as an item of its own with `page.yaml` beside it: who sent it, when, the device if known, its format and declared ppi, and the photos cut from it |
| Cut from | A photo's link to the page it was cut from, and where on the page it lay (`front.cut_from`, `front.bounds`); the page lists its photos (`photos`) |
| Supersedes | A later scan of the print a copy was made from names the copy (`supersedes`); the site shows the scan in the copy's place, and the copy stays |

## What changes

- `item.Receipt` carries `kind`: `photo` or `page`, from what the bag
  holds (`data/page.yaml` makes a page); absent while reserved. A bag
  holding both records is refused as a bad bag. A page's picture needs
  renditions like any other, so the deposit rule is unchanged.
- The site: a page's item page shows the file as sent, labelled *Page*,
  and its record (sender, received, device, format, ppi, the photos cut
  from it, each linked); a photo's item page says which page it was cut
  from and where; the person page lists photos first and pages after
  them, and leaves a superseded copy off the gallery while keeping its
  page, which says what superseded it.
- README (vocabulary, the receipt), docs/archive.md (*Depositing an
  item*), this story.

## Acceptance

The deposit:

| Bag holds | Kind | Answer |
|---|---|---|
| `photo.yaml`, a picture | photo | held as today |
| `page.yaml`, a picture, renditions for it | page | `201 held`, receipt `kind: page` |
| `page.yaml`, a picture, no renditions | page | `400 renditions`, as for a photo |
| neither record | photo | held: the record is not checked |
| both records | | `400`, a bad bag |
| reserved, nothing held | | the receipt has no `kind` |

The site, person 0 holding photo 0, photo 1, page 3, photo 4 cut from 3,
photo 5 superseding 4:

| Where | Shows |
|---|---|
| person page gallery | 0, 1, 5, then 3; not 4 |
| page 3's item page | the file as sent as *Page*, its copies; sender, received, device, format, ppi; *Photos cut from it*: 4, linked |
| photo 4's item page | *Cut from* page 3, linked, with where on the page; *Superseded by* 5, linked |
| photo 5's item page | *Supersedes* 4, linked |
| a link to an item the person does not hold | the id, unlinked |

## Out of scope

- Validating `page.yaml`'s fields, or that a `cut_from` names a held item:
  the archive checks neither record's contents.
- Perceptual dedupe between a copy and a later scan (#33's second slice).
- Albums referencing items by id (none do yet), so "albums keep the id they
  had" needs nothing.
- Links to an item homed with another person: shown as a bare id.

## Decisions

The kind is read off the bag rather than declared in the deposit: the bag
is the record, and a client cannot then say one thing and send another.
`page.yaml` is not validated because `photo.yaml` is not; the archive
holds and checks bags, the depositor owns the records.

## Done when

- [ ] tests express the acceptance tables and pass
- [ ] README and docs/archive.md updated
- [ ] changelog fragment
- [ ] issue closed with a link to the release
