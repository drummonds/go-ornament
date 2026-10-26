# 004 — List a person's items through the service (#67)

**Status:** in progress
**Roadmap:** none — needed by bytestone-editor#3

## Why

The editor finds a person with `GET /people?q=` and then needs that
person's items to open one; today an item is reached only by typing its
id. `Items` knows every item's home but offers no way from a home to its
items, so `GET /people/{id}/items` answers `405`.

A person may come to hold thousands of items, so the listing is paged
from the start: the client may set the page size, the service caps it,
and both start at 1000.

## What changes

- `item.Items.Homed(home)`: the receipts of every item homed with a
  person, held and reserved alike, in item-id order.
- `GET /people/{id}/items[?limit=N][&after=ITEM]` on the service: a JSON
  array of receipts, the same `Receipt` shape as `GET /items/{item}`.
  `limit` is the page size, 1000 by default and at most (`MaxPage`);
  `after` is the last item of the previous page. When items remain the
  answer carries `Link: </people/{id}/items?after=…&limit=…>; rel="next"`.
  The body stays a bare array so the clients that decode receipts today
  keep working.
- README's service table and docs/archive.md (*Listing a person's items*,
  a decision table).

## Acceptance

| Person | `limit` | `after` | Answer |
|---|---|---|---|
| not in the register | any | any | `404` |
| id does not parse | any | any | `400` |
| in the register, no items | | | `200 []`, no `Link` |
| holds items `2` (held), `5` (reserved); another person holds `3` | | | `200 [2, 5]` in that order, each the receipt `GET /items/{item}` gives; no `Link` |
| holds 1001 items | absent | absent | 1000 receipts; `Link` to the next page with `after` the 1000th and `limit=1000` |
| holds 1001 items | `5000` | absent | the same: the page size is capped at 1000 |
| holds 1001 items | `1000` | the 1000th | the 1001st alone; no `Link` |
| holds items `2`, `5`, `7` | `2` | absent | `[2, 5]`; `Link` with `after=5&limit=2` |
| holds items `2`, `5`, `7` | `2` | `5` | `[7]`; no `Link` |
| any | `0`, `-1`, `x` | | `400` |
| any | | not an item id | `400` |

## Out of scope

- Fields from `photo.yaml` in the listing; the editor fetches them per
  item (#49).
- Items of other people that show this person: no such link in the data.
- A page size settable per instance or on the command line: the cap is a
  constant until a client needs otherwise.

## Decisions

Paging by cursor (`after` the last item id) rather than offset: item ids
are the order, a page stays right while items are being reserved, and the
next link is cheap to make. The page is signalled in a `Link` header so
the body remains the array the issue asks for.

## Done when

- [x] tests express the acceptance table and pass
- [x] README and docs/archive.md updated
- [x] changelog fragment
- [ ] issue closed with a link to the release
