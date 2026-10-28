# 007 — Search over folded names (#77)

**Status:** in progress (steps 1 to 3 built; release pending)
**Roadmap:** towards #10 (search and an index by name, place and year)

## Why

Search is a stand-in twice over: the front page narrows the list in
the page by JavaScript substring (#76), and `GET /people?q=` matches
case-insensitively. Neither reads a name the way its bearer would in
their own script, and neither scales past a list in the page. The
browser can never hold twenty billion names; what scales is the index,
and the reason to run Go in the browser (wasm) is one matcher in both
places: the page and the service, and later the key a database indexes.

## Vocabulary

| Term | Meaning |
|---|---|
| Name | What a record calls a person, as written: `name` and `short` |
| Folded name | The search form of a name: what is left when script-specific variation that does not tell people apart is removed (`names.Fold`) |
| Word | A run of a folded name between spaces; in scripts written without spaces (Han) each character is a word |
| Query | What a searcher typed; folded the same way |
| Match | Every word of the folded query is a prefix of some word of the folded name, in any order (`names.Match`); an empty query matches every name |
| Key | The shard a word belongs to: its first two runes (`names.KeyLen`), or the whole word when shorter: an initial, a Han character |
| Shard | One file of the static index, `names/<key>.json`: everyone with a word of that key in their name or short form, in folded-name order |

## Folding

| Variation | Rule | Example |
|---|---|---|
| Case | folded | *Drummond* → `drummond`; *Виктория* → `виктория` |
| Compatibility forms | NFKD | fullwidth *Ｖｉｃｔｏｒｉａ* → `victoria` |
| Combining marks | stripped | *José María* → `jose maria`; *ΒΑΣΊΛΗΣ* → `βασιλησ` (final sigma folds to sigma); Arabic harakat dropped |
| Letters that do not decompose | mapped to their plain letters | ø→o, æ→ae, œ→oe, ß→ss, ł→l, đ→d, ð→d, þ→th |
| Arabic alef with hamza or madda | plain alef | *أحمد* → `احمد`; tatweel dropped |
| Han | each character a word | *李白* → `李 白` |
| Apostrophes | dropped | *O'Brien* → `obrien` |
| Other punctuation, brackets, hyphens | a space | *Drummond (née Tyssen-Amherst)* → `drummond nee tyssen amherst` |
| Spaces | single, trimmed | |

Not folded, and so not matched, until a later story: transliteration
between scripts (*Victoria* does not find *Виктория*), and German *ö*
written *oe*.

## Matching

| Name | Query | Match |
|---|---|---|
| Victoria Alexandrina Drummond | `vict dru` | yes: each word a prefix |
| Victoria Alexandrina Drummond | `Drummond Victoria` | yes: order free |
| Victoria Alexandrina Drummond | `ria` | no: a prefix, not a substring |
| Victoria Drummond | `Victoria Drummond Smith` | no: a query word unmatched |
| Ødegaard | `odeg`, `ødeg` | yes |
| 李白 | `白` | yes: each character a word |
| Виктория Иванова | `Victoria` | no: no transliteration yet |
| any | (empty) | yes |

## The index

Each entry (`id`, `name`, `short`, `years`, `summary`) is written into
the shard of every word of its name and short form, so *Victoria
Alexandrina Drummond* is in `vi`, `al` and `dr`. A query looks in one
shard, that of its longest word (the most selective; the first of
equals), and the whole query is matched within it.

| Query | Shard fetched | Then |
|---|---|---|
| `vict` | `vi` | matched within |
| `vi dru` | `dr` | *vi* must also match within |
| `v` | `v` | the one-letter words only: initials. One letter finds initials, two find names |
| `李` | `李` | a Han character is a whole word and a whole key |
| (empty) | none | nothing listed |
| a key no name has | none: `404` | nothing listed |

The key is two runes rather than one so that a sandbox of a million
names has shards of tens of kilobytes, not megabytes, at the price of
the one-letter rule above.

## What changes

1. `names`, a public package: `Fold`, `Match`, `Key` and `Keys`, pinned by the tables above.
2. `GET /people?q=` uses `names.Match` over the name and short form, so a prefix finds a name and a substring does not.
3. `internal/index`: the shards (`Shards`, `Shard`, `Find`); the build writes them; the front page's `kinship.wasm` (story 006) fetches one per query and lists the matches.

## Out of scope

- Transliteration between scripts, and *oe* for *ö*: above.
- Place and year in the search (#10).
- The database index (#7, #11): the folded form is its key when it comes.
