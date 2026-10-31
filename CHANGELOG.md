# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.18.0] - 2026-10-31

- `GET /items/{item}/fixity` and `life-weaver fixity [-archive DIR] [ITEM ...]` recompute a held item's checksums from the bag on disk, every byte read, and report every fault by file: a payload or tag file hashing otherwise, a listed file gone, a file under `data/` unlisted, or the manifest rewritten since the service started; the command, `task fixity`, is the monthly fixity run over every held item, or the items named, failing on any fault. The receipt stays the cheap call for looking up; the fixity is for verifying, as bytestone-scan does for a completed scan

### Added

- `GET /items/{item}/fixity` and `life-weaver fixity [-archive DIR] [ITEM ...]` recompute a held item's checksums from the bag on disk, every byte read, and report every fault by file: a payload or tag file hashing otherwise, a listed file gone, a file under `data/` unlisted, or the manifest rewritten since the service started; the command, `task fixity`, is the monthly fixity run over every held item, or the items named, failing on any fault. The receipt stays the cheap call for looking up; the fixity is for verifying, as bytestone-scan does for a completed scan (#87)

## [0.17.0] - 2026-10-31

- Story 009, proposed: floral margins on the front page, florilegium's procedurally drawn stems, leaves and flowers (Kevin Raymond, MIT) ported to Go and written by the build as `site/margin.svg` in the site's link ink, down both sides of the front page on wide screens, in light and dark; the story weighs the port against a rendered picture and drawing in wasm, and leaves the seed (the day, or the featured life) open

### Added

- Story 009, proposed: floral margins on the front page, florilegium's procedurally drawn stems, leaves and flowers (Kevin Raymond, MIT) ported to Go and written by the build as `site/margin.svg` in the site's link ink, down both sides of the front page on wide screens, in light and dark; the story weighs the port against a rendered picture and drawing in wasm, and leaves the seed (the day, or the featured life) open (#82)

## [0.16.0] - 2026-10-31

- Search performance: a release gate, `TestSearchAnswersWithinBudget`, that `go test` runs with the rest (`GET /people?q=` over 10,000 synthetic people answers every shape of query within 100 ms), and a ladder, `task perf`, that measures the same queries at 1,000 to 1,000,000 people; the ladder shows the scan linear at 2.2 µs a person, the budget passed near 45,000 and a million taking 2.2 s, and `research/search-scaling.md` finds the time in folding each name per query (folded once at load the scan would cost 34 ns a person, under budget to some three million) — roadmap #81. `person.NewRegister` builds a register from records in hand, checked as `Load` checks a directory

### Added

- Search performance: a release gate, `TestSearchAnswersWithinBudget`, that `go test` runs with the rest (`GET /people?q=` over 10,000 synthetic people answers every shape of query within 100 ms), and a ladder, `task perf`, that measures the same queries at 1,000 to 1,000,000 people; the ladder shows the scan linear at 2.2 µs a person, the budget passed near 45,000 and a million taking 2.2 s, and `research/search-scaling.md` finds the time in folding each name per query (folded once at load the scan would cost 34 ns a person, under budget to some three million) — roadmap #81. `person.NewRegister` builds a register from records in hand, checked as `Load` checks a directory (#80)

## [0.15.0] - 2026-10-28

- The front page opens with a featured life (the best-recorded person, Victoria Drummond on production, else the best-connected) and their family drawn as a tree a generation a row, the count of lives, a slogan and a search box; choosing a match opens the kinship overlay, Go compiled to wasm in the browser, which draws the shortest chain of parents, children and spouses from that person to the featured life. Towards #6, #10 and #16; Search over folded names: `names`, a public package, folds a name to its search form (case, marks, undecomposable letters, Han characters as words, Arabic alef forms, punctuation) and matches a query to it by word prefix; `GET /people?q=` and the front page's search (`kinship.wasm`) both use it, and the site ships the index as shards by two-rune prefix, `names/<key>.json`, fetched one per query. Towards #10

### Added

- The front page opens with a featured life (the best-recorded person, Victoria Drummond on production, else the best-connected) and their family drawn as a tree a generation a row, the count of lives, a slogan and a search box; choosing a match opens the kinship overlay, Go compiled to wasm in the browser, which draws the shortest chain of parents, children and spouses from that person to the featured life. Towards #6, #10 and #16 (#76)
- Search over folded names: `names`, a public package, folds a name to its search form (case, marks, undecomposable letters, Han characters as words, Arabic alef forms, punctuation) and matches a query to it by word prefix; `GET /people?q=` and the front page's search (`kinship.wasm`) both use it, and the site ships the index as shards by two-rune prefix, `names/<key>.json`, fetched one per query. Towards #10 (#77)

## [0.14.0] - 2026-10-27

 - `GET /version` names the archive instance serving (`instance.name`, `instance.purpose`, `instance.slot`) beside the release, so a client can tell production from a scratch or scale instance (bytestone-scan#99); Instance slots: `archive.yaml` names a `slot` 0–9 (production is 0, said or not; a scratch or scale instance names its own), and `serve` listens on `localhost:8321+slot` unless `-addr` says otherwise, first asking who is on that address: nothing, it listens; the same instance, it says so and stops; another instance or anything else, it refuses naming what has the address. Several instances serve at once, and a scratch run cannot take production's address by accident (bytestone-scan#101); Page items: a file received from elsewhere (a copy emailed, a phone photograph of prints) is an item of its own with `page.yaml` beside it, and the receipt names every held item's `kind`, `photo` or `page`, read off the bag; a bag holding both records is refused. The site shows a page's file as sent and its record with the photos cut from it linked, a photo's `front.cut_from` page and where on it the print lay, lists pages after photos in the gallery, and follows `supersedes`: a later scan of the print a copy was made from takes the copy's place while the copy's page stays (bytestone-scan#102)

### Added

- `GET /version` names the archive instance serving (`instance.name`, `instance.purpose`, `instance.slot`) beside the release, so a client can tell production from a scratch or scale instance (bytestone-scan#99) (#70)
- Instance slots: `archive.yaml` names a `slot` 0–9 (production is 0, said or not; a scratch or scale instance names its own), and `serve` listens on `localhost:8321+slot` unless `-addr` says otherwise, first asking who is on that address: nothing, it listens; the same instance, it says so and stops; another instance or anything else, it refuses naming what has the address. Several instances serve at once, and a scratch run cannot take production's address by accident (bytestone-scan#101) (#71)
- Page items: a file received from elsewhere (a copy emailed, a phone photograph of prints) is an item of its own with `page.yaml` beside it, and the receipt names every held item's `kind`, `photo` or `page`, read off the bag; a bag holding both records is refused. The site shows a page's file as sent and its record with the photos cut from it linked, a photo's `front.cut_from` page and where on it the print lay, lists pages after photos in the gallery, and follows `supersedes`: a later scan of the print a copy was made from takes the copy's place while the copy's page stays (bytestone-scan#102) (#72)

## [0.13.0] - 2026-10-26

 - `GET /people/{id}/items` lists the receipts of every item homed with a person, held and reserved alike, in item-id order, one page at a time: `?limit=N` sets the page size (1000 by default and at most) and `?after=ITEM` starts past that item; a `Link: …; rel="next"` header carries the next page while items remain. `404` for a person not in the register, `400` for a limit under 1 or an `after` that is not an item id. Needed by bytestone-editor#3

### Added

- `GET /people/{id}/items` lists the receipts of every item homed with a person, held and reserved alike, in item-id order, one page at a time: `?limit=N` sets the page size (1000 by default and at most) and `?after=ITEM` starts past that item; a `Link: …; rel="next"` header carries the next page while items remain. `404` for a person not in the register, `400` for a limit under 1 or an `after` that is not an item id. Needed by bytestone-editor#3 (#67)

## [0.12.0] - 2026-10-26

 - archive.yaml at the root of every archive instance names it (`name`) and says what it is for (`purpose`: `production`, `scratch` or `scale`); the public package `archive` reads it (`archive.Load`) and `Instance.Bulk()` is the refusal a bulk writer calls before touching production. `build` and `serve` load it first, report the instance on starting and refuse a tree without the file; `task archive:pull`, `push` and `diff` carry it with the people tree; production and the mirror have theirs

### Added

- archive.yaml at the root of every archive instance names it (`name`) and says what it is for (`purpose`: `production`, `scratch` or `scale`); the public package `archive` reads it (`archive.Load`) and `Instance.Bulk()` is the refusal a bulk writer calls before touching production. `build` and `serve` load it first, report the instance on starting and refuse a tree without the file; `task archive:pull`, `push` and `diff` carry it with the people tree; production and the mirror have theirs (#36)

## [0.11.0] - 2026-10-26

 - `pid` and `person` are public packages (were `internal/`): bytestone-loader imports the id and the record rather than carrying copies. A marshalled `Person` carries only the fields that are set (`omitempty`)

### Changed

- `pid` and `person` are public packages (were `internal/`): bytestone-loader imports the id and the record rather than carrying copies. A marshalled `Person` carries only the fields that are set (`omitempty`) (#61)

## [0.10.0] - 2026-10-25

 - The item page lists each side's copies under its picture: the master from the bag (format, pixel size, `master_ppi` from `photo.yaml`, file size) as a download, and the display, thumbnail and tiny renditions with theirs, each a link (#58); The masters are published: the build copies each side's master, the payload file its `recipe.yaml` names, beside the item page under its own name (`items/<item>/front.tif`), and the tiny rendition with it; `recipe.yaml` stays the archive's (#58)

### Added

- The item page lists each side's copies under its picture: the master from the bag (format, pixel size, `master_ppi` from `photo.yaml`, file size) as a download, and the display, thumbnail and tiny renditions with theirs, each a link (#58) (#58)

### Changed

- The masters are published: the build copies each side's master, the payload file its `recipe.yaml` names, beside the item page under its own name (`items/<item>/front.tif`), and the tiny rendition with it; `recipe.yaml` stays the archive's (#58) (#58)

## [0.9.0] - 2026-10-25

 - Items on the person page are laid out like an album, one thumbnail each linking to the item's own page at `/<id>/items/<item>/`, which shows the front, the back when there is one, and the photo record: description, the claims (date taken, photographer, what the back says) with their sources, provenance, credit and batch (#50); The person page opens with a portrait, the new record field `portrait` (a file under `files/`), beside the name and summary; the *Family* table goes, the facts panel already listing the family (#51); `task lecture`, `task lecture:files` and `task site`: the site build no longer renders the Victoria Drummond lecture and pulls its files into the mirror; the lecture repo puts them into the archive (#53)

### Changed

- Items on the person page are laid out like an album, one thumbnail each linking to the item's own page at `/<id>/items/<item>/`, which shows the front, the back when there is one, and the photo record: description, the claims (date taken, photographer, what the back says) with their sources, provenance, credit and batch (#50) (#50)
- The person page opens with a portrait, the new record field `portrait` (a file under `files/`), beside the name and summary; the *Family* table goes, the facts panel already listing the family (#51) (#51)

### Removed

- `task lecture`, `task lecture:files` and `task site`: the site build no longer renders the Victoria Drummond lecture and pulls its files into the mirror; the lecture repo puts them into the archive (#53) (#53)

## [0.8.0] - 2026-10-25

 - The person page shows the held items: after the albums, an *Items* section with each item's front `thumb.jpg` linking to its `display.jpg` from the latest recipe under `renditions/<item>/`, the back beside it when there is one, caption from `photo.yaml` (`description`, else what the back says) and credit; an item with no renditions is left off and the build reports it (#40)

### Added

- The person page shows the held items: after the albums, an *Items* section with each item's front `thumb.jpg` linking to its `display.jpg` from the latest recipe under `renditions/<item>/`, the back beside it when there is one, caption from `photo.yaml` (`description`, else what the back says) and credit; an item with no renditions is left off and the build reports it (#40) (#40)

## [0.7.0] - 2026-10-24

 - `GET /version` says which life-weaver release the archive service is, and `serve` prints it on starting (#44)

### Added

- `GET /version` says which life-weaver release the archive service is, and `serve` prints it on starting (#44) (#44)

## [0.6.0] - 2026-10-24

 - `PUT /items/{item}` takes the bag under `bag/` with each master's renditions under `renditions/<recipe>/` (`display.jpg`, `thumb.jpg`, `tiny.jpg`, `recipe.yaml`; the back's under `back/`), refuses a deposit without them with `400 renditions`, and places them in the person's `renditions/<item>/<recipe>/` (#39)

### Changed

- `PUT /items/{item}` takes the bag under `bag/` with each master's renditions under `renditions/<recipe>/` (`display.jpg`, `thumb.jpg`, `tiny.jpg`, `recipe.yaml`; the back's under `back/`), refuses a deposit without them with `400 renditions`, and places them in the person's `renditions/<item>/<recipe>/` (#39) (#39)

### Roadmap

- #36 archive.yaml: every archive instance names itself (name, purpose); serve and build report it, and bulk tools refuse a production archive

## [0.5.0] - 2026-10-24

 - ROADMAP: #36 filed under *Archive*: every archive instance names itself in `archive.yaml` (name, purpose) so `serve` and `build` report which instance they are on and bulk tools refuse a production archive; the ground for scratch and scale instances beside the one on the NAS

### Added

- Deposits through the archive service: `POST /people/{id}/items` reserves an item id under its home person, `PUT /items/{item}` takes the bag (a tar of its directory), verifies its manifests and answers a receipt (`held` with the payload checksums; the same bag twice is one item; `409 duplicate` naming the item that already holds a picture in it, `409 conflict` for other contents under a held id), `GET /items/{item}` is the receipt again. Decision table in `docs/archive.md`, *Depositing an item* (#33)

### Changed

- ROADMAP: #36 filed under *Archive*: every archive instance names itself in `archive.yaml` (name, purpose) so `serve` and `build` report which instance they are on and bulk tools refuse a production archive; the ground for scratch and scale instances beside the one on the NAS (#36)

## [0.4.0] - 2026-10-24

 - The archive service, first slice (stage 2 of `docs/archive.md`): `life-weaver serve` serves the register over HTTP, `GET /people[?q=words]` (entries whose name or short form holds every word of `q`) and `GET /people/{id}` (the record as JSON). `task serve` runs it; `.env` may set `BYTESTONE_ARCHIVE` and `BYTESTONE_ADDR`; the site preview is `task preview`; One directory per person in the archive, `people/<dir>/` with `person.yaml`, `files/`, `items/`, `renditions/`, found from the id by length-first Crockford pairs (`0/00`, `1/01/00`, `3/0j/m1/fj/00`; `life-weaver dir`); record file paths are relative to it. `deposits/` goes: the lecture's files are Victoria Drummond's. `task person:pull ID=…` and `person:push` sync one person entire

### Added

- The archive service, first slice (stage 2 of `docs/archive.md`): `life-weaver serve` serves the register over HTTP, `GET /people[?q=words]` (entries whose name or short form holds every word of `q`) and `GET /people/{id}` (the record as JSON). `task serve` runs it; `.env` may set `BYTESTONE_ARCHIVE` and `BYTESTONE_ADDR`; the site preview is `task preview` (#23)

### Changed

- One directory per person in the archive, `people/<dir>/` with `person.yaml`, `files/`, `items/`, `renditions/`, found from the id by length-first Crockford pairs (`0/00`, `1/01/00`, `3/0j/m1/fj/00`; `life-weaver dir`); record file paths are relative to it. `deposits/` goes: the lecture's files are Victoria Drummond's. `task person:pull ID=…` and `person:push` sync one person entire (#28)

## [0.3.0] - 2026-10-24

 - The records and the files they name are the bytestone archive on the NAS (`/volume1/H3Archive/bytestone`: `people/`, `deposits/`, `items/`, `renditions/`), the primary store; the repo keeps only the builder. `life-weaver build -archive DIR` replaces `-people` and `-root`; the laptop builds from a mirror of the register and deposits (`task archive:pull`, `archive:push`, `deposit:lecture`). Design in `docs/archive.md`; `data/people` from the repo: the records live in the archive

### Changed

- The records and the files they name are the bytestone archive on the NAS (`/volume1/H3Archive/bytestone`: `people/`, `deposits/`, `items/`, `renditions/`), the primary store; the repo keeps only the builder. `life-weaver build -archive DIR` replaces `-people` and `-root`; the laptop builds from a mirror of the register and deposits (`task archive:pull`, `archive:push`, `deposit:lecture`). Design in `docs/archive.md` (#22)

### Removed

- `data/people` from the repo: the records live in the archive (#22)

## [0.2.0] - 2026-10-19

## [0.1.0] - 2026-10-19

 - First life: Victoria Drummond and her family, with the lecture, on i.bytestone.uk

### Added

- Person IDs: integers written as lower-case Crockford base32 in URLs and
  file names; `life-weaver id` converts either way.
- Person records as `data/people/<id>.yaml`: names, birth, death and
  burial, parents, marriages, a Markdown biography, photograph albums,
  documents, links and sources. Children, siblings and the other side of
  a marriage are derived.
- `life-weaver build` renders the register as a static site: an index, a
  page per person with an infobox and family table, albums, documents
  (Markdown rendered as pages, the rest offered for download).
- A resource may be a directory: a web page with its own `index.html` and
  assets, published under the person as it is.
- The first records: Victoria Drummond, her parents and her three
  siblings, with the lecture (script; slides in the browser with Marp's
  presenter view, as PDF and as PowerPoint; notes) from the sibling
  `victoria-drummond-lecture` repo.
