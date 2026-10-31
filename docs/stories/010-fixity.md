# 010 — Fixity: an item's checksums recomputed from disk (#87)

**Status:** done (v0.18.0); #90 adds `unrendered`
**Roadmap:** #25 — the monthly fixity run; companion to bytestone-scan #118

## Why

The receipt (`GET /items/{item}`) answers from the index the service
read at start, so a client verifying a deposit learns what the manifest
said, not what the files are now. The format statement promises a
scheduled fixity check that recomputes every checksum on every copy and
reports any that differ. Nothing did that.

## What changes

- `item.Fixity`: the bag read again, every fault named by file
  (`docs/archive.md`, *Fixity*); `item.Held` lists the held ids.
- `GET /items/{item}/fixity` answers it; `404` for an id never given out.
- `life-weaver fixity [-archive DIR] [ITEM ...]` (`task fixity`): one
  line per item, failing on any fault; refuses an item named that is
  not held.
- README (*The archive service*), docs/archive.md, this story.

## Acceptance

The table in docs/archive.md, *Fixity*.

## Out of scope

Repairing a bag: the archive reports, the depositor decides. Fixity of
renditions, which are rebuilt, not preserved; but a picture no rendition
names is reported as `unrendered` (#90), and re-developing it is #89
(the service takes renditions for a held item) with bytestone-scan#126. An archive-wide endpoint:
a terabyte is not an HTTP call; the command runs where the tree is.

## Done when

- [x] tests express the acceptance table and pass
- [ ] bytestone-scan verify asks the endpoint when the service has it
