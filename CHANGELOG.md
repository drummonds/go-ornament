# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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
