# Search scaling — how far `GET /people?q=` goes, and what each remedy buys

What the service's search costs as the register grows, where the time
goes, and what the three remedies named in story 008 would each buy,
measured where it was cheap to measure and marked as an estimate where
not. Tooling: `task perf` (the ladder, `BenchmarkSearch` in
`internal/archive`); the probes below were throwaway benchmarks in the
same package over the same synthetic register.

**Date**: 2026-10-31
**Branch**: story/80-search-performance (v0.15.0 plus the story)
**Platform**: Linux amd64, AMD Ryzen 7 255, Go 1.27, one query at a time
through the handler in memory

## The ladder

| People | one | none | many | list | Allocated per query (one) | Allocations |
|---|---:|---:|---:|---:|---:|---:|
| 1,000 | 2.2 ms | 2.1 ms | 2.2 ms | 3.0 ms | 0.8 MB | 14,700 |
| 10,000 | 21 ms | 20 ms | 23 ms | 32 ms | 8 MB | 147,000 |
| 100,000 | 234 ms | 222 ms | 239 ms | 291 ms | 83 MB | 1,470,000 |
| 1,000,000 | 2.2 s | 2.3 s | 2.4 s | 2.9 s | 829 MB | 14,700,000 |

Linear in the register at every rung: 2.2 µs and 14 allocations a
person. The query's shape changes only the answer's size (*list*, the
whole register as JSON, is a third dearer). The 100 ms budget of the
release gate is passed at about 45,000 people.

## Where the time goes

Two probes over the 100,000 rung, and a CPU profile of the *none* query:

| Probe | Per query | Per person | Allocations |
|---|---:|---:|---:|
| The full query (`none`) | 234 ms | 2.3 µs | 14 |
| `names.Match` alone over every name, no handler, no JSON | 212 ms | 2.1 µs | 14 |
| The same scan over names folded once beforehand (`strings.HasPrefix` over each person's folded words) | 3.4 ms | 34 ns | 0 |

| Profile (CPU, `none`, 100,000) | Share |
|---|---:|
| `names.Fold` (NFKD twice, lower-casing, the builder, `strings.Fields`) | 52% |
| Garbage collection and allocation (`spanClass`, `scanSpan`, `tryDeferToSpanScan`, `memclr`) | ~25% |
| Everything else: routing, the match itself, JSON | the rest |

So the cost is folding each name on each request, and the garbage that
folding makes; matching is a rounding error. Folding once, at load,
takes the scan from 2.2 µs to 34 ns a person, sixty-five times less,
and the scan stays linear.

## What each remedy buys

| Remedy | Cost per query | Under 100 ms to | Measured? | What it costs elsewhere |
|---|---|---:|---|---|
| Today: fold every name per query | 2.2 µs × people | 45,000 | yes (ladder) | nothing |
| Fold once at load, scan the folded words | 34 ns × people | ~3,000,000 | yes (probe; the handler and JSON add a little) | the folded words held in memory: an estimated 100–150 bytes a person, so ~150 MB at a million (not measured); load time grows by one fold per person, ~2 µs |
| An index by `names.Key` in memory, as the site's shards (story 007) | 34 ns × the shard's people | depends on the largest shard: common keys (`ma`, `jo`, `al`) hold a few per cent of all names, so perhaps 30–60 million people | no | the index: every person under each of their words' keys, two to four entries each |
| A database column of the folded words (#7), a prefix query on a B-tree | milliseconds, flat in people | any size the database holds | no | the words become rows: a table of (word, person), two to four rows a person; the match becomes one query per query word, intersected |

A scan of any kind does not reach the aim of twenty billion lives: at
34 ns a person that is eleven minutes a query. The index is what
scales, in memory while the register fits there and in the database
after; folding once at load is the step that buys the next two orders
of magnitude for a day's work.

## What was not measured

- Load time and memory of the register itself at scale (`person.Load`
  walks the tree and parses YAML; a million files is a different
  problem from a million names).
- Concurrent clients: one query at a time throughout. The scan is
  read-only over an immutable register, so queries parallelise across
  cores, but the laptop's sixteen cores are not the NAS's.
- The size of the largest shard at a million synthetic names, which the
  in-memory index's ceiling depends on; `internal/index.Shards` over the
  synthetic register would give it.

## Method notes

The synthetic register draws names from pools across the scripts
`names.Fold` handles (Latin plain and accented, Cyrillic, Greek, Arabic,
Han), three or four words a person, seeded so a run is comparable with
the last; its names are longer than most English ones, so 2.2 µs is a
little pessimistic for a British peerage and about right for the world.
Victoria Drummond is planted last and alone of her names so that the
*one* query finds exactly one person and the scan cannot stop early.
