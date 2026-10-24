# life-weaver

The builder for [i.bytestone.uk](https://i.bytestone.uk): a record and a
life history for each person, one page each, as a cross between an
encyclopaedia entry and a family-tree profile. The aim is a place for
twenty billion lives; the first is Victoria Drummond.

The records and files are not in this repo. They are the
[bytestone archive](docs/archive.md) on the NAS; this repo is the builder
that turns the archive into the site.

## IDs

Each person has a number. In URLs and file names it is written in
[Crockford base32](https://www.crockford.com/base32.html), lower case:
`0`, `a` (10), `z8` (1000), `jm1fj00` (20 billion). The alphabet drops
`i l o u`, and decoding takes `o` as `0` and `i`, `l` as `1`, so an ID
read aloud or off paper still finds its page. Base64 would save one
character at the price of case-sensitive URLs and file names.

```sh
life-weaver id 20000000000   # jm1fj00
life-weaver id jm1fj00       # 20000000000
```

## Records

`people/<id>.yaml` in the archive, one per person. File paths are
relative to the archive root, so a record names a deposit's file as
`deposits/victoria-drummond-lecture/images/father.jpg`.

| Field | What |
|---|---|
| `name`, `short` | Full name; the short form links use |
| `summary` | One line under the name |
| `born`, `died`, `buried` | `date` (ISO prefix: `1894`, `1894-10`, `1894-10-14`) and `place` |
| `parents` | IDs. Children and siblings are derived from these |
| `marriages` | `spouse` ID, `date`, `place`; recorded once, shown on both pages |
| `bio` | Markdown, the life story |
| `albums` | Titled sets of photographs: `file`, `caption`, `credit` |
| `resources` | Documents: `title`, `file`, `note`. Markdown becomes a page; a directory (a web page with its `index.html` and assets) is published as it is; anything else is a download |
| `links` | Pages elsewhere |
| `sources` | Markdown lines |

Every file a record names is published, so a photograph or document goes
into a record only once its rights allow it on a public site.

## Vocabulary

| Term | Meaning |
|---|---|
| Person | A life; identified by an ID |
| Record | The YAML file holding what we know of a person |
| Register | A directory of records with the ties between them checked |
| Family | A person's parents, spouses, siblings and children, derived from the register |
| Event | A dated, placed moment: birth, death, burial, marriage |
| Album, Photo | Pictures we may publish, with credit |
| Resource | A document about the person the site publishes |
| Archive | The primary store on the NAS: the register, deposits, items and renditions ([docs/archive.md](docs/archive.md)) |
| Deposit | Files a depositor contributed, kept as laid out, that records name by path |
| Mirror | The laptop's copy of the archive's register and deposits, which the build reads |
| Site | The static output: `/` index, `/<id>/` page, `/<id>/<file>` downloads, `/<id>/<name>/` document pages |

## Usage

```sh
task archive:pull      # NAS → mirror (~/.local/share/bytestone/archive): people/, deposits/
task build             # mirror → site/
task lecture           # render the Victoria Drummond lecture deck in ../victoria-drummond-lecture
task deposit:lecture   # its images, script and outputs → the mirror's deposits/victoria-drummond-lecture
task site              # lecture, deposit, build
task archive:push      # mirror → NAS (adds and updates; never deletes on the NAS)
task serve             # preview site/ locally
task check             # fmt, vet, test
```

Edit a record in the mirror, then `task archive:push`. `tp pages deploy`
sends `site/` to its host.

## Links

| | |
|---|---|
| Site | https://i.bytestone.uk |
| Documentation | https://life-weaver.docs.bytestone.uk |
| Source | https://git.bytestone.uk/hum3/life-weaver |
| Lecture | https://git.bytestone.uk/hum3/victoria-drummond-lecture |
