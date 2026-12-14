# The banner

`banner.svg` heads the repository's README, `social.svg` is its social preview, and
`mark.svg` is the mark, the spread in small. The Go program in this folder draws all
three with [Pinax](https://github.com/mab-go/pinax), so do not edit them by hand:
change the program, then run `make banner` from the repository root. `make
banner:check`, which CI runs, fails when any of them is stale.

The program is a Go module of its own, so the `sheets-mcp` binary, its `go.mod`, and
`make vuln` do not see it. Pinax is its only direct dependency. `make banner:lint`
lints it with the root `.golangci.yml`, and `make cyclo` covers it with the rest of
the repository.

## The drawing

The banner is a ledger lying open, seen from above: violet cloth boards with darker
corners, two page blocks with their leaves' edges stepped along the fore-edges, and a
shadow in the gutter. Bookkeepers have called a ledger's ruled grid of columns and
rows a *spread sheet* since at least 1906; this one is spread across both facing
pages and ruled as one sheet, in a copying ink's violet.

A stub down the left numbers the rows, and letters over the boxhead name the columns,
A to G, as a spreadsheet addresses its cells. Each column's head is written once, by
hand, over rows of entries set in type. That is the shape of a sheets-mcp answer in
TOON (the names once, the values under them), and it is what header detection looks
for: text in the first row, figures below it.

The motto is "Asked in words. Answered in rows." The four keynotes at the right are
the asking: requests a person might make of the sheet, each numbered where the spread
answers it in rows.

1. **"What are the columns?"** The heads, written once.
2. **"Which rows are active?"** A tick in the margin by each row a lookup found, and a
   steel rule laid under one of them.
3. **"Clear that status."** The value rubbed out of its cell, with the cell's rules
   still standing: `sheets_clear` clears values and keeps the sheet's structure.
4. **"Add 240 Spruce Dr."** The new row after the last, half written, with a pen put
   down at its next cell.

Section A-A, under the plan, cuts across the spread through the spine: the boards
hatched, and the leaves curling down into the fold. Lines of projection tie the
section to the plan.

The title block gives the name and the motto, the exchange as a person sees it. Its
three cells give the same exchange as it crosses the wire: JSON in, TOON out, through
seven tools.

## The mark

The mark is the spread in small: the violet boards, two pale pages, the boxhead's
violet band across both, and three ruled rows of short figures. It reads down to 32
pixels; at 16 it is a violet frame around two pale pages under one band.

## The social preview

GitHub takes the social preview only as an uploaded image, under Settings, General,
Social preview, at most 1 MB. Render `social.svg` at 1280 by 640 in a browser and save
that, for instance with headless Chrome, run from this folder:

```bash
google-chrome --headless --hide-scrollbars --window-size=1280,640 \
    --screenshot=social.png "file://$PWD/social.svg"
```

The paper's grain brings the PNG close to the limit. A JPEG at quality 90 is far
smaller and looks the same, for instance with ImageMagick:

```bash
convert social.png -quality 90 social.jpg
```

## The same bytes on every CPU

The program draws the same bytes on every run and every CPU, which is what lets `make
banner:check` run in CI. Go may compile `x + y*z` as one fused multiply-add on CPUs
that have one (arm64, and amd64 built for `GOAMD64=v3`), which rounds differently. So
the program rounds every product or quotient that may reach a sum where it is
computed, as `float64(y*z)`, and measures lengths with `math.Sqrt`, never
`math.Hypot`. CI checks the banner on both of those CPUs as well.

## The fonts

Pinax sets the lettering in Inter Display SemiBold, Inter Regular, and JetBrains Mono
Regular, which it embeds and draws as outlines, so the SVGs look the same whatever
fonts a viewer has. All three are under the SIL Open Font License 1.1; see Pinax's
README for their versions and licenses.
