# life-weaver — project notes

Read the global instructions first; this file adds only what is repo-specific.

- The builder for i.bytestone.uk. The records and the files they name
  are the bytestone archive on the NAS, one directory per person
  (`people/<pid.Dir>/person.yaml`), not in this repo (`docs/archive.md`:
  endpoint, layout, stages); the laptop works from a mirror at
  `~/.local/share/bytestone/archive`. `site/` is derived
  and gitignored. README has the record format and the vocabulary — use
  those names in code, tests and docs.
- IDs are `internal/pid`: Crockford base32, lower case. Never introduce
  another encoding or a case-sensitive one; URLs use the id and the
  archive uses `pid.Dir` of it, nothing else.
- Victoria Drummond's documents and photographs come from the sibling
  checkout `../victoria-drummond-lecture`; `task lecture` renders them
  there and `task lecture:files` copies them into Victoria Drummond's
  `files/` in the mirror. Its
  `ATTRIBUTIONS.md` is the rights register: a record names only files
  marked *Ours* or *Public domain*, or licensed for public use.
- Tests use fixtures under `testdata/`, never the archive or the lecture
  repo.
