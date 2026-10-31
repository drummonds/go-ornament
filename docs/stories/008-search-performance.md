# 008 — Search performance: a gate and a ladder (#80)

**Status:** built
**Roadmap:** #81 (search past 45,000 people), towards #10 (search and an index by name, place and year)
and #7 (records in Postgres)

## Why

`GET /people?q=` is how a client finds a person: bytestone-scan asks it
for a batch's home person as the operator types. It scans the register,
folding every name for every query (story 007), which is fine for seven
people and for sandboxes of thousands, and nobody knew where it stopped
being fine. Two tests settle that: a gate that a release cannot pass
without the search answering adequately, and a ladder that says how the
cost grows with the register and where it passes the budget, so the
story that fixes it is scheduled by a number and not a feeling.

## Vocabulary

| Term | Meaning |
|---|---|
| Budget | What answering adequately means: one query, the service otherwise idle, in 100 ms (`searchBudget`), so a client typing sees matches at once |
| Gate | `TestSearchAnswersWithinBudget`: every query shape over a register of 10,000 (`gateSize`) answers within the budget. A test like any other, so `task check` and `tp release` run it; `-short` skips it |
| Ladder | `BenchmarkSearch`, run by `task perf`: the same query shapes at each rung, so the cost per person and the rung where the budget is passed are read off the output |
| Rung | A size of register the ladder measures: 1,000, 10,000, 100,000, 1,000,000 (`scales`) |
| Query shape | How a search comes: *one* finds one person among many (`vict dru`), *none* finds nobody (`zzqx`), *many* finds a large share (`ma`, a two-letter prefix), *list* is no query at all, the whole register, which clients also fetch |
| Synthetic register | `person.NewRegister` over names drawn from pools across the scripts `names.Fold` handles (Latin plain and accented, Cyrillic, Greek, Arabic, Han), the same every run; Victoria Drummond last and alone of her names |

## The gate

| Condition | Outcome |
|---|---|
| Every shape's median of five queries over 10,000 people within 100 ms | passes |
| Any shape over the budget | fails, naming the shape, its time and the budget |
| `vict dru` does not find Victoria Drummond alone | fails before timing: the search is wrong, not slow |
| `go test -short` | skipped |

## The ladder

`task perf` on the laptop (AMD Ryzen 7 255, Go 1.27, 2026-10-30), one
query at a time, through the handler in memory, so what is measured is
the service's own work and not the socket:

| People | one | none | many | list | Allocated per query (one) |
|---|---|---|---|---|---|
| 1,000 | 2.2 ms | 2.1 ms | 2.2 ms | 3.0 ms | 0.8 MB |
| 10,000 | 21 ms | 20 ms | 23 ms | 32 ms | 8 MB |
| 100,000 | 234 ms | 222 ms | 239 ms | 291 ms | 83 MB |
| 1,000,000 | 2.2 s | 2.3 s | 2.4 s | 2.9 s | 829 MB |

## Where it stops scaling

The cost is linear in the register, about 2.2 µs and 14 allocations a
person, whatever the query: the time goes on folding each name (NFKD
twice, the lower-casing, the builder), not on matching or on writing the
answer. The shapes differ only in the answer's size, which is why *list*
is a third dearer. So the budget is passed at about 45,000 people, a
tenth of the way to the first scanned peerage, and a million people take
over two seconds a query.

What this says about the next story: folding once at load would remove
the 14 allocations and most of the time, and leave a scan that is still
linear; an index by `names.Key`, which the site already ships as shards,
would make the cost that of one shard; and a database index (#7) is the
same key in a column. `research/search-scaling.md` measures where the
time goes and what each remedy buys (folding once: 34 ns a person, under
budget to some three million). Which remedy, and at what rung, is that
story's decision, made against those tables.

## What changes

1. `person.NewRegister`, a register from records in hand, checked as
   `Load` checks a directory (`Load` now reads the files and calls it).
   Public because the loader may one day hold records before writing them,
   as the test does.
2. `internal/archive`: the synthetic register, the gate and the ladder.
3. `task perf` runs the ladder.

## Out of scope

- Making the search scale: above.
- Load time and memory of the register at scale, and concurrent clients;
  the ladder measures one query at a time.
- The front page's search, which fetches one shard and does not touch the
  service.

## Decisions

The gate is a test with a budget rather than a benchmark compared to a
baseline: a release should fail on a number a reader can defend
(100 ms, a client typing), not on a ratio to last time, and `go test`
runs it without being asked. Its register is 10,000, four times under
where the ladder says the budget is passed, so a slow laptop does not
fail a release the search would pass on the NAS.

The ladder calls the handler in memory rather than a listening server:
the socket adds a fixed cost per query which would hide the slope at the
bottom rungs and is not the service's to improve.

Names are synthetic, not fixtures: `testdata/` holds a handful of records
for the behaviour tests, and a million records on disk would be a
corpus, not a fixture. The pools cross scripts so that folding costs
what it costs on real names, and the seed is fixed so that a run is
comparable with the last.
