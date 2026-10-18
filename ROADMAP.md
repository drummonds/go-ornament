# Roadmap

Milestones for i.bytestone.uk. Items become forge issues labelled
`roadmap` (`tp roadmap add`) once the repo is on git.bytestone.uk.

## Demo — Victoria Drummond and her family

- Victoria's page with the lecture (script, slides, notes) and a family album.
- Stub pages for her parents and siblings, linked both ways.
- Served at i.bytestone.uk from the shared static host alongside the tartan dictionary.

## Richness — what a page can carry

- Thumbnails and a lightbox-free gallery for albums (go-thumbnails).
- The HTML slide deck served alongside the PDF, with its images.
- Timelines and voyage maps from the lecture's boat2map charts.
- Citations: sources as structured references, footnotes in the biography.
- Grandparents, in-laws and descendants drawn from the register as a small tree.

## Scale — many lives

- Records move from YAML files to Postgres (go-postgres), the files becoming an import.
- ID allocation: next free number, reserved ranges, redirects for merged records.
- Build only the pages whose records changed.
- Search and an index by name, place and year.

## Own infrastructure

- i.bytestone.uk on its own host, pages served from the database rather than rebuilt.
- Image storage and a CDN.
- Backup and restore for the register.

## Interaction

- Suggesting a correction or an addition to a record.
- Accounts, provenance of every edit, and review before publication.
- A signed-in user has their own place in the register; from it, kinship diagrams to any person, drawn in the browser (wasm).
