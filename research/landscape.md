# Landscape — what i.bytestone.uk is for, and who else is doing it

The focus, written down so it can be held against other sites; then a
survey of the sites that share any part of it, and a count. Dated
because the field moves: Storied was World Archives in 2022, Lives of
the First World War closed as a project in 2019.

**Date**: 2026-10-31

## The focus

i.bytestone.uk is a public archive of lives, one page a person, built
so that cousins can share what they know and find each other. Three
steps, in order:

| Step | What | Who sees it |
|---|---|---|
| 1. Public record | A record and a life history for each person, with the documents and photographs the family holds, published under rights that allow it (README: *Records*; the lecture repo's ATTRIBUTIONS.md). The dead; living people only by their own hand | Anyone, no account |
| 2. How we relate | A reader's own place in the register and the path from them to any person (roadmap #16); stories that run across several lives rather than sitting in one | Anyone, for the dead; the living choose |
| 3. Revealing to close cousins | Living people and recent detail shown only to those the register proves are near kin, so cousins can find one another without the world watching | Close cousins, verified |

The first step is the deliverable now. Steps 2 and 3 are the roadmap's
*Interaction* section and are not started.

What makes it unlike a tree site: the page is a biography with its
evidence, not a node with dates; the archive, not the site, is the
primary store (docs/archive.md); and it is a builder anyone could run
over their own archive, not a hosted service with a single tree.

## Who shares it

One row a site. The three columns answer the three steps; *Open text*
asks whether a reader may reuse the writing, which is what makes an
archive public rather than merely visible.

| Site | Kind | 1. Public life stories | 2. Kinship from the reader | 3. Reveal to near kin | Open text |
|---|---|---|---|---|---|
| [WikiTree](https://www.wikitree.com/) | One shared tree, volunteer-run, free | Yes: a biography per profile, sourced; seven privacy levels, *Public* not allowed for the living | Yes: relationship finder to any profile | Closest found: *MyCousins* lists private profiles to roughly second cousins, hiding the relationship | No: platform licence, members keep copyright ([terms](https://www.wikitree.com/about/terms.html)) |
| [WeRelate](https://www.werelate.org/) | Genealogy wiki, Foundation for On-Line Genealogy | Yes: wiki pages for people, narrative possible; no living people by policy | No | No | **Yes**: CC BY-SA |
| [FamilySearch Family Tree](https://www.familysearch.org/) | One shared tree, church-run, free | Partly: *Memories* (stories, photos, audio) attach to persons and are public by default, even for the living; the tree itself is facts | Yes: relationship to the signed-in user | No; *Family Groups* share private memories by invitation, not by proven kinship | No: perpetual licence to FamilySearch |
| [Geni](https://www.geni.com/) | One World Family Tree, MyHeritage-owned | Partly: *About* text per profile, lightly sourced; 200M+ profiles | Yes: path to any profile | No; privacy by profile, not by distance | No: content viewable only through the service |
| [Storied](https://storied.com/) | Commercial, ex World Archives (Jan 2023) | Yes: stories are the unit, public or private; AI-drafted *StoryAssist* | No | Private groups by invitation | No |
| [Permanent.org](https://www.permanent.org/) | Non-profit archive, endowment-funded | Private by default; a *Public Gallery* opt-in | No | Share with family by invitation | No |
| [Lives of the First World War](https://livesofthefirstworldwar.iwm.org.uk/) | IWM, 2014–2019, now static | Yes: 8M seeded life stories, public added evidence; the nearest precedent for a biography-with-evidence page at scale | No | n/a (all dead) | Not stated |
| [Houshamadyan ODA](https://www.houshamadyan.org/oda.html) | Community archive, Ottoman Armenians | Yes: family-held photographs, letters, objects, with the family's account | No | n/a | Not stated |
| [Sackett family](https://sackettfamily.info/) | One-name study, Guild of One-Name Studies | Yes: 11,000 sketches plus Bibles, diaries, letters | No | No | No |
| Personal "cousin bait" blogs | Thousands, Blogger/WordPress | Yes: stories and photographs posted so cousins search and find them | No | No, but contact is the aim | Rarely stated |
| [greatgramps](https://pypi.org/project/greatgramps/), webtrees, TNG, GedSite | Builders a family runs itself | The output is a tree with notes; greatgramps is static, one page a person | Yes: relation to a root person | Login-gated living data (webtrees) | Whatever the family sets |

### The count

Of the sites surveyed, step 1 (public life stories with evidence) is
shared by eight, if the one-name studies and the cousin-bait blogs are
counted as classes. Open text, the thing that makes step 1 an archive
rather than a display, is shared by one: WeRelate. Step 2 is offered by
the four shared-tree sites and by the self-run builders, always for
the signed-in user against a single tree. Step 3, disclosure by proven
nearness of kin, is done by nobody as a rule; WikiTree's MyCousins is
the only feature found that uses kinship distance to decide what a
reader sees, and it hides the relationship rather than revealing the
person.

So the near neighbours are WikiTree (biography, kinship, a hint of
step 3, but closed text and one hosted tree), WeRelate (open text,
narrative, but no kinship tools and no living people) and Lives of the
First World War (the page shape at scale, now frozen). Nobody surveyed
combines open text, a biography with its evidence, and kinship-gated
disclosure; nobody is a builder over an archive the family keeps.

## What to take from them

- WikiTree's MyCousins threshold (about second cousins by common
  ancestor, first cousins by marriage) is a tested answer to "how near
  is near" for step 3.
- FamilySearch's public-by-default Memories for the living is the
  cautionary case: the default must be private for the living (the
  focus already says so).
- WeRelate shows an open licence on the text is possible on a shared
  tree and is the only one that does it; the rights register pattern
  (ATTRIBUTIONS.md) is how this site gets there file by file.
- Lives of the First World War seeded 8M stubs from a record set and
  let the public add evidence; the lives diary's marks (research/lives-diary.md)
  assume seeding from registers in the same way.
