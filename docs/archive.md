# The bytestone archive

The primary store behind i.bytestone.uk: the register of person records,
the files the records name, and the archived items. It lives on the NAS.
The site is a read copy built from it, and this repo holds only the
builder. Proposed 2026-10-24; stage 1 is life-weaver#22.

## Vocabulary

| Term | Meaning |
|---|---|
| Archive | The primary store: one directory tree on the NAS, below |
| Register | `people/<id>.yaml`, the person records (README) |
| Deposit | A set of files a depositor contributes, kept as it laid them out, under `deposits/<name>/`; records name files in it by path |
| Depositor | A tool or repo that writes into the archive: bytestone-scan, the lecture repo, a laptop editing records |
| Item | One archived thing with its own id, a BagIt bag under `items/<id>/` (life-weaver#19; the format statement) |
| Rendition | A derived access copy of an item, under `renditions/`; rebuildable, not preserved |
| Mirror | The laptop's copy of `people/` and `deposits/` only, the build's input until the build runs on the NAS |
| Site | The read copy the public sees, built from the archive and rsynced to its host |

## Endpoint and layout

| | |
|---|---|
| Host | `humphrey@10.0.0.1`, SSH port 5522 (the Synology NAS, HDTLServer) |
| Root | `/volume1/H3Archive/bytestone` |
| Transport | rsync over SSH. DSM must have the rsync service enabled for the account, or its rsync answers *Permission denied* after a successful login |
| Capacity | volume1 has 5.5 TB free; the layout is meant to hold 1–2 TB before it is restructured |

```
bytestone/
  people/<id>.yaml
  deposits/<name>/...
  items/<id>/            bagit.txt, manifests, data/
  renditions/<id>/...
```

The Taskfile's `NAS`, `ARCHIVE` and `MIRROR` vars are the one place the
endpoint is written. Moving the archive to a dedicated share later is a
`mv` on the NAS and a change to `ARCHIVE`.

## Flow

```d2
direction: right
depositors: Depositors {
  scan: bytestone-scan
  lecture: victoria-drummond-lecture
  laptop: records edited on the laptop
}
archive: Archive, on the NAS {
  people
  deposits
  items
  renditions
}
site: i.bytestone.uk
depositors -> archive: "stage 1: rsync over SSH\nstage 2: the archive service's API"
archive -> site: "stage 1: pull to the mirror, build, tp pages deploy\nstage 3: build on the NAS, rsync out"
```

Writes go from depositors to the archive; publishing goes from the archive
to the site. Nothing goes from the site back.

## Stages

| Stage | Delivers | Where |
|---|---|---|
| 1 | The endpoint and layout above; the existing records, the lecture deposit and the first bag moved; `life-weaver build -archive`; the mirror with `task archive:pull` and `archive:push`; `data/` gone from the repo | #22 |
| 2 | An archive service with an API that owns the tree: deposit an item, fetch an item or its rendition, read and update the register and albums. Every CLI is a client of it; run locally, the CLI starts and stops an instance (`start`, `stop`) rather than writing the tree itself. bytestone-scan deposits bags and updates lists through it | roadmap, *Archive* |
| 3 | The build runs on the NAS and publishes NAS → site. A publication mark per person (what was last published, from which record and files) so a publish rebuilds and sends only the people whose record or files changed | roadmap, *Archive*; #9 |
| 4 | Past 1–2 TB: items sharded by id prefix, the monthly fixity run, the offsite copy | roadmap, *Archive*; bytestone-scan roadmap 10 |

## Decisions

| Choice | Taken | Alternative | Why |
|---|---|---|---|
| Where on the NAS | A directory under the existing `H3Archive` share | A dedicated `bytestone` share with a 2 TB quota, its own snapshots and Hyper Backup task | A share needs DSM; the directory needs nothing and moves later with one `mv`. The dedicated share is the better end state: the quota is the capacity cap and the backup task is the offsite copy |
| What the laptop holds | A mirror of `people/` and `deposits/` only | Mount the share (sshfs, NFS); mirror everything | Items are the bulk and the build does not read them yet. A mount makes every build a network read; the mirror is local and `pull` is incremental. `push` never deletes on the NAS, so a stale mirror cannot remove anything |
| Who writes the tree | Stage 1: rsync from each depositor. Stage 2 on: the archive service only, through its API | CLI tools writing the tree directly | One writer owns ids, manifests and the register's invariants; clients stay thin; local use is `start`, call, `stop` |
| Where the build runs | Stage 1: the laptop, from the mirror. Stage 3: the NAS | Always the laptop | At 1–2 TB the published files cannot pass through a laptop. The site build copies every published file into `site/`; on the NAS (Btrfs) that copy can be a reflink |
| Records' history | Not kept yet | A git repo in `people/`, as the format statement keeps bag sidecars | Needed, but the service of stage 2 decides who commits; not before |
