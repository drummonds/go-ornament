# 007 — Search over folded names (#77)

**Status:** in progress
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
| Shard | One file of the static index, the folded names that start with a prefix (later in this story) |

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

## What changes

1. `names`, a public package: `Fold` and `Match`, pinned by the tables above.
2. `GET /people?q=` and the front page's search both use it, the page through `kinship.wasm`, which becomes the page's Go.
3. A sharded static index by folded prefix, fetched on demand.

This commit is step 1.
