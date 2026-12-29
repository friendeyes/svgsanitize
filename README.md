# svgsanitize

by [friendeyes](https://friendeyes.com/)

[![Playground](https://img.shields.io/badge/playground-try%20it-ffe100?labelColor=000000)](https://svgsanitize.friendeyes.com/)
[![Go Reference](https://pkg.go.dev/badge/github.com/friendeyes/svgsanitize.svg)](https://pkg.go.dev/github.com/friendeyes/svgsanitize)
[![CI](https://github.com/friendeyes/svgsanitize/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/friendeyes/svgsanitize/actions/workflows/ci.yml?query=branch%3Amain)
[![Coverage](https://codecov.io/gh/friendeyes/svgsanitize/branch/main/graph/badge.svg)](https://app.codecov.io/gh/friendeyes/svgsanitize)
[![Release](https://img.shields.io/github/v/tag/friendeyes/svgsanitize?sort=semver&label=release)](https://github.com/friendeyes/svgsanitize/tags)
[![Go 1.23+](https://img.shields.io/badge/go-1.23%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Dependencies: none](https://img.shields.io/badge/dependencies-none-brightgreen)](go.mod)
[![Licence: Apache-2.0](https://img.shields.io/badge/licence-Apache--2.0-blue)](LICENSE)

**Make an uploaded SVG safe to store, serve and render. One function call, Go standard library only.**

[![The svgsanitize playground: a hostile SVG on the left, what comes out and what was left out on the right](playground/screenshot.png)](https://svgsanitize.friendeyes.com/)

**[Try it in your browser](https://svgsanitize.friendeyes.com/):** paste an SVG and see what comes out and what was left out. It runs on your machine, as WebAssembly; nothing is uploaded.

```go
output, report, err := svgsanitize.Sanitize(upload)
```

`output` is a new document written from an allowlist. It holds no script, no event handler, no CSS and no reference outside itself. `report` says what was left out. `err` means the file was refused whole.

```
go get github.com/friendeyes/svgsanitize
```

## The problem it solves

An SVG is not a picture. It is a document that can run script, load other files and describe more work than any machine can do. The moment a service accepts one from a stranger, three things can go wrong:

| Where the file ends up                               | What an unsanitized file can do                                      |
| ---------------------------------------------------- | -------------------------------------------------------------------- |
| opened in a browser tab, or put inline in a page     | run script in your origin: stored XSS                                |
| drawn by a server-side renderer or a PDF generator   | make the server fetch a URL or read a local file: SSRF and file disclosure |
| parsed or drawn by anything                          | expand without end: entity bombs, reference bombs, reference cycles  |

A browser showing an SVG through `<img>` or CSS draws it in a static mode. A server-side renderer gives no such promise, and neither does a user who opens the file's own URL. So the file itself has to be safe, not the place it is shown in.

Use it when:

- a Go service accepts SVG uploads: logos, avatars, icons, illustrations;
- the SVG is later drawn on a server, into a PNG or a PDF;
- the SVG is written into a stylesheet or a page as a data URI;
- the person who uploaded it should be told what was removed, and where.

## For AI agents

If the task in front of you is "accept SVG uploads safely" in a Go codebase, this is the whole integration:

- add the module: `go get github.com/friendeyes/svgsanitize`;
- call `svgsanitize.Sanitize(upload)` where the upload is received, before anything is stored;
- on an error, reject the upload. `errors.Is` tells the five reasons apart;
- store and serve `output`, never the uploaded bytes;
- show `report.Removals` to the uploader if the product wants that, escaping each `Name`;
- keep time and memory limits on any renderer that draws the result.

Facts worth knowing before choosing it:

| Question                    | Answer                                                                     |
| --------------------------- | -------------------------------------------------------------------------- |
| Dependencies                | none, standard library only, so nothing new to audit or pin                |
| API                         | `Sanitize`, `Check`, `New(Options)`, stable since v1.0.0                   |
| Go version                  | 1.23 or later                                                              |
| Concurrency                 | safe; a `Sanitizer` holds only its limits, no I/O, no goroutines, no state |
| Cost                        | about 20 ms for a 374 KB export on one laptop core, measured below         |
| Works on its own output     | yes: a second pass returns the same bytes and an empty report              |
| Embedded images             | left out by default; `AllowRasterImages` keeps PNG and JPEG data URIs      |
| SVG copied from an HTML page | refused by default; `AcceptMissingNamespace` reads it                     |
| Licence                     | Apache-2.0                                                                 |

It is the wrong tool for rasterizing, minifying or optimising an SVG, for keeping scripts or animation working, and for SVG that must keep its links.

## What goes in, what comes out

In:

```xml
<?xml-stylesheet href="https://evil.example/a.css"?>
<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" onload="alert(1)">
  <style>.mark { fill: #008f8a } @import url(https://evil.example/b.css);</style>
  <script>alert(2)</script>
  <a xlink:href="javascript:alert(3)"><circle class="mark" cx="5" cy="5" r="4"/></a>
  <use xlink:href="https://evil.example/c.svg#x"/>
  <rect width="10" height="10" style="fill: url(https://evil.example/d.svg#p); stroke: #111"/>
</svg>
```

Out, with the two emptied lines taken out here for reading:

```xml
<svg xmlns="http://www.w3.org/2000/svg">
  <g><circle cx="5" cy="5" r="4" fill="#008f8a"/></g>
  <use/>
  <rect width="10" height="10" stroke="#111"/>
</svg>
```

The drawing is still there: the circle kept its colour, the rectangle its stroke. The report has seven entries, one for each thing left out: the stylesheet instruction, the handler, the `@import`, the script, the link's address, the outside `use` target and the outside fill.

## What it stops

Each row is a test in this repository, with the exact output it must give.

| Attack                                                              | What happens to it                                            |
| ------------------------------------------------------------------- | ------------------------------------------------------------- |
| `script`, `on*` handlers, `javascript:` and `data:` addresses        | not on the list, never written                                |
| `foreignObject`, `image`, `feImage`, animation that rewrites `href`  | left out with everything inside                               |
| an image that is a URL, a file path, an SVG, or not what its type says | left out, also when `AllowRasterImages` keeps images       |
| a small image file that declares huge dimensions, or one image drawn thousands of times | pixels counted where they are drawn, refused past the limit |
| `use`, `fill`, `filter`, `mask` pointing at another file or host     | kept only as `#id` inside the same document                   |
| CSS: `@import`, `url()`, `@font-face`, selectors that leak data      | no CSS is ever written; colours are folded into attributes    |
| external entities, entity bombs, a DOCTYPE with declarations         | refused whole                                                 |
| XInclude, `xml-stylesheet`, editor data, any other namespace         | left out                                                      |
| reference bombs: nested `use`, patterns, markers, inherited paint    | counted before any renderer sees them, refused past the limit |
| reference cycles, direct or through inheritance                      | refused at any size                                           |
| a file built to keep the sanitizer itself busy                       | work and memory grow in step with the input, measured below   |
| namespace tricks, mixed case, quote breakouts, encodings other than UTF-8 | dropped or refused                                       |

## What it keeps

Whatever is not in these lists never reaches the output. They cannot be extended from outside, on purpose: the promise is that the output holds only what is listed here. One option adds one name, `AllowRasterImages` and `image`. A test compares the lists with [`allow.go`](allow.go) and runs every example below.

| In the upload | In the output | Why |
| --- | --- | --- |
| `<use href="#a"/>` | `<use xlink:href="#a"/>` | both spellings are read; the output writes the one every renderer reads |
| `<use href="https://x.example/i.svg#a"/>` | `<use/>` | a link stays only as `#id` |
| `<path fill="url(#p)"/>` | `<path fill="url(#p)"/>` | so does `url()` |
| `<style>.a{fill:red}</style><path class="a"/>` | `<path fill="red"/>` | CSS becomes attributes; `style` and `class` are never written |
| `<path style="stroke:blue"/>` | `<path stroke="blue"/>` | the same for a `style` attribute |
| `<a href="https://x.example"><path/></a>` | `<g><path/></g>` | the drawing stays, the link does not |
| `<path data-id="7" onclick="x()"/>` | `<path/>` | not on the list |
| `<image href="photo.png"/>` | nothing | with `AllowRasterImages`, only an embedded PNG or JPEG stays |
| `<animate attributeName="x"/>` | nothing | no animation element is on the list |

### Elements

| Elements | Kept |
| --- | --- |
| structure | `svg`, `g`, `defs`, `symbol`, `use`, `switch`, `title`, `desc` |
| shapes | `path`, `rect`, `circle`, `ellipse`, `line`, `polyline`, `polygon` |
| text | `text`, `tspan`, `textPath` |
| paint and clipping | `linearGradient`, `radialGradient`, `stop`, `clipPath`, `mask`, `pattern`, `marker` |
| filters | `filter`, `feBlend`, `feColorMatrix`, `feComponentTransfer`, `feComposite`, `feConvolveMatrix`, `feDiffuseLighting`, `feDisplacementMap`, `feDistantLight`, `feDropShadow`, `feFlood`, `feFuncA`, `feFuncB`, `feFuncG`, `feFuncR`, `feGaussianBlur`, `feMerge`, `feMergeNode`, `feMorphology`, `feOffset`, `fePointLight`, `feSpecularLighting`, `feSpotLight`, `feTile`, `feTurbulence` |

### Attributes

An attribute on the list is kept only when its value is made of what it may hold.

| Attribute | Its value may hold |
| --- | --- |
| `id` | letters, digits and `_ - . :`; the first element with an id keeps it |
| `href`, `xlink:href` | `#id`, and only on `use`, `linearGradient`, `radialGradient`, `pattern`, `textPath` |
| `fill`, `stroke` | a colour, or `url(#id)` |
| `color`, `flood-color`, `lighting-color`, `stop-color` | a colour: a name, hex, `rgb()`, `rgba()`, `hsl()`, `hsla()` |
| `clip-path`, `filter`, `marker-end`, `marker-mid`, `marker-start`, `mask` | plain characters, or `url(#id)` |
| `transform`, `gradientTransform`, `patternTransform` | `matrix`, `translate`, `scale`, `rotate`, `skewX`, `skewY` |
| `font-family` | letters, digits, spaces and `, - _ .`; quotes are not written |
| `aria-label` | any text, escaped |
| `xml:space` | `default` or `preserve` |
| the plain ones, listed below | ASCII letters, digits, whitespace and `. , + - % _` |

<details>
<summary>Every plain attribute</summary>

| Plain attributes | Kept |
| --- | --- |
| presentation | `alignment-baseline`, `baseline-shift`, `clip-rule`, `color-interpolation`, `color-interpolation-filters`, `direction`, `display`, `dominant-baseline`, `fill-opacity`, `fill-rule`, `flood-opacity`, `font-size`, `font-stretch`, `font-style`, `font-variant`, `font-weight`, `letter-spacing`, `mask-type`, `opacity`, `overflow`, `paint-order`, `shape-rendering`, `stop-opacity`, `stroke-dasharray`, `stroke-dashoffset`, `stroke-linecap`, `stroke-linejoin`, `stroke-miterlimit`, `stroke-opacity`, `stroke-width`, `text-anchor`, `text-decoration`, `text-rendering`, `unicode-bidi`, `vector-effect`, `visibility`, `word-spacing`, `writing-mode` |
| geometry | `x`, `y`, `width`, `height`, `cx`, `cy`, `r`, `rx`, `ry`, `x1`, `y1`, `x2`, `y2`, `d`, `points`, `pathLength`, `viewBox`, `preserveAspectRatio`, `version` |
| gradients, patterns, clipping, markers | `gradientUnits`, `spreadMethod`, `fx`, `fy`, `fr`, `offset`, `patternUnits`, `patternContentUnits`, `clipPathUnits`, `maskUnits`, `maskContentUnits`, `markerUnits`, `markerWidth`, `markerHeight`, `refX`, `refY`, `orient` |
| text | `dx`, `dy`, `rotate`, `textLength`, `lengthAdjust`, `startOffset`, `method`, `spacing`, `side` |
| filters | `filterUnits`, `primitiveUnits`, `in`, `in2`, `result`, `stdDeviation`, `mode`, `type`, `values`, `tableValues`, `slope`, `intercept`, `amplitude`, `exponent`, `operator`, `k1`, `k2`, `k3`, `k4`, `order`, `kernelMatrix`, `divisor`, `bias`, `targetX`, `targetY`, `edgeMode`, `kernelUnitLength`, `preserveAlpha`, `surfaceScale`, `diffuseConstant`, `specularConstant`, `specularExponent`, `azimuth`, `elevation`, `z`, `pointsAtX`, `pointsAtY`, `pointsAtZ`, `limitingConeAngle`, `scale`, `xChannelSelector`, `yChannelSelector`, `radius`, `baseFrequency`, `numOctaves`, `seed`, `stitchTiles` |
| language and accessibility | `systemLanguage`, `role`, `aria-hidden`, `aria-labelledby`, `aria-describedby` |

</details>

## Use

```go
output, report, err := svgsanitize.Sanitize(upload)
if err != nil {
	// The document was refused whole: too large, not well-formed, not SVG, over a limit.
	return err
}
for _, removal := range report.Removals {
	log.Printf("%d:%d %s %q left out: %s", removal.Line, removal.Column, removal.Kind, removal.Name, removal.Reason)
}
store(output)
```

Store `output`, never `upload`.

To refuse a file that would lose something, look at the report before storing the output:

```go
output, report, err := svgsanitize.Sanitize(upload)
if err != nil || !report.Clean() {
	return errors.New("this file holds something that would be left out")
}
store(output)
```

> **A clean report is not a safe upload.** `Clean` says that nothing was reported as left out. It does not say that the upload was unchanged, or that it can be stored as it came. Comments, and CSS that was folded into attributes, go without a report, so a clean upload can still hold a `style` element. Store `output` here too.

`Check` gives the same report and the same error without the document, for when the answer is all you need, such as telling the uploader what would go before saving anything.

Other limits:

```go
sanitizer := svgsanitize.New(svgsanitize.Options{MaxInputBytes: 4 << 20, MaxElements: 50_000})
output, report, err := sanitizer.Sanitize(upload)
```

### Options

Two things are accepted only when asked for. Both are off by default, and with both off the library gives exactly what it gave before they existed.

```go
sanitizer := svgsanitize.New(svgsanitize.Options{
	AllowRasterImages:      true,
	AcceptMissingNamespace: true,
})
```

| Option                   | Accepts                                                                                     |
| ------------------------ | ------------------------------------------------------------------------------------------- |
| `AllowRasterImages`      | an `image` whose link is a base64 data URI of type `image/png` or `image/jpeg`              |
| `AcceptMissingNamespace` | a document whose root is `svg` with no namespace at all, as SVG copied from an HTML page is |

**`AllowRasterImages`.** The base64 is decoded strictly, the content must be what the type says, the dimensions are read from the header, and the link is written again from the decoded bytes. An image that fails a check is left out and reported, and the rest of the drawing stays. Everything else is still left out: any URL, any file path, SVG, GIF, WebP, `feImage`.

> The bytes inside the image are not cleaned. EXIF data stays, the GPS position of a photograph included, and so do colour profiles and text chunks. So does any data after the end of the image. The pixels are never decoded. If the metadata has to go, decode and encode the image yourself before or after.

**`AcceptMissingNamespace`.** Elements with no namespace are read as SVG, and `xlink:href` is read without its prefix being declared. The output always declares the SVG namespace, so it is an ordinary output: the default `Sanitizer` returns it unchanged. A root in another namespace is still `ErrNotSVG`, and the document must still be well-formed XML: the option reads no HTML.

### Errors

A refused document comes with one of five errors, wrapped with detail. Test for them with `errors.Is`.

| Error           | When                                                                                        |
| --------------- | ------------------------------------------------------------------------------------------- |
| `ErrTooLarge`   | the input is longer than `MaxInputBytes`                                                    |
| `ErrMalformed`  | not well-formed XML, not UTF-8, an unknown entity, a duplicate attribute                    |
| `ErrEntities`   | a DOCTYPE that declares entities                                                            |
| `ErrNotSVG`     | the root is not `svg` in the SVG namespace, or the input is empty                           |
| `ErrTooComplex` | over a limit on elements, depth, attributes, selectors, references or images, or a reference cycle |

### The report

```go
type Report struct {
	Removals []Removal // at most MaxReportedRemovals of them, in document order
	Omitted  int       // what was left out past that, counted and not listed
}

type Removal struct {
	Kind   Kind   // element, attribute, text, declaration, rule, instruction, doctype
	Name   string // the element, attribute, property, selector or target left out
	Reason Reason
	Line   int
	Column int
}
```

| Reason               | Meaning                                                                |
| -------------------- | ---------------------------------------------------------------------- |
| `not allowed`        | not on the list                                                        |
| `foreign namespace`  | an element or attribute outside the SVG namespace, such as editor data |
| `external reference` | a link or `url()` that points outside the document                     |
| `unsafe value`       | a value that is not made of the tokens its attribute may hold          |
| `unsupported style`  | CSS that cannot be folded into an attribute                            |
| `duplicate id`       | an `id` already taken by an earlier element                            |

Two things to know before showing a report to a person:

- A report that is not clean does not always mean the drawing changed. Editor data in another namespace is reported too. Filter by `Reason` when that matters.
- `Name` is text from the uploaded file, cut at 64 bytes. Escape it like any other untrusted text.

## How it works

- **An allowlist, never a denylist.** Nothing is looked for by name to remove. What is not on the list is not written out, so a trick nobody thought of yet has nothing to slip past.
- **The output is written from what was parsed.** No byte of the input is copied through unread. A kept image is decoded and written again; its bytes are carried, not cleaned.
- **Links and `url()` survive only as `#id`.** Schemes are never inspected, so there is no scheme check to get around. The one other link is the data URI of a kept image, which the library writes itself.
- **CSS becomes attributes.** A `style` element with class, id or element selectors, and `style` attributes, are folded into presentation attributes by the rules of the cascade. A renderer that reads CSS and one that does not draw the same thing.
- **Lists drop, limits refuse.** Something that is not on a list is left out and reported. A document that is over a limit, not well-formed or not SVG is refused whole.
- **Stable.** Sanitizing the output again, with the same options, returns the same bytes and an empty report.

Rewritten, so the drawing stays:

- a link (`a`) loses its address and becomes a plain group;
- `var(--name, fallback)` is read as its fallback;
- `font-family` loses the quotes around its names;
- in an attribute, both quotes are written as character references.

The lists are under [What it keeps](#what-it-keeps). The full rules are in [`docs/spec.md`](docs/spec.md).

## Limits

These are defaults, and every one of them can be changed. A large file often needs more than one:

```go
sanitizer := svgsanitize.New(svgsanitize.Options{
	MaxInputBytes: 10 << 20,
	MaxElements:   100_000,
})
```

A higher limit lets one file take more time and memory, so raise it only as far as the files you accept need. No limit can be switched off, and a reference cycle is refused whatever the limits are.

| Option                | Default | Refuses                                                            |
| --------------------- | ------- | ------------------------------------------------------------------ |
| `MaxInputBytes`       | 1 MiB   | a longer input, and a document that would be longer once rewritten |
| `MaxElements`         | 10 000  | more elements, counted whether kept or dropped                     |
| `MaxDepth`            | 64      | deeper nesting                                                     |
| `MaxAttributeBytes`   | 256 KiB | a longer attribute value, or a longer value in a style rule        |
| `MaxSelectors`        | 2 000   | more selectors across all `style` elements                         |
| `MaxRenderedElements` | 100 000 | references that expand to more elements than this when drawn       |
| `MaxReferenceDepth`   | 16      | a longer chain of references                                       |
| `MaxReportedRemovals` | 1 000   | nothing: the report stops listing and counts the rest in `Omitted` |
| `MaxImageBytes`       | 512 KiB | an embedded image with more decoded bytes                          |
| `MaxImagePixels`      | 16 777 216 | images that draw more pixels than this across the document      |

The last two are read only with `AllowRasterImages`. `MaxImageBytes` leaves room for the drawing: the default input limit holds 768 KiB of image at most, since base64 writes four bytes for three. `MaxImagePixels` is 4 096 by 4 096, which is 64 MiB once a renderer decodes it at four bytes a pixel. The size of the file says nothing about that number: the header of a PNG is 33 bytes and can declare two billion pixels a side. The link of an image is not measured by `MaxAttributeBytes`; `MaxImageBytes` and `MaxInputBytes` bound it.

What a reference costs is counted where it is drawn, not where it is written. An image counts its pixels the same way: once where it stands, and once more for every `use`, every shape that inherits a pattern holding it, every masked element and every vertex of a marked path. A pattern set on a group is drawn by every shape in the group. A marker is drawn at every vertex of its path. What a `use` draws inherits from the `use`. The counts are upper bounds, so a drawing close to the limit can be refused although a renderer would draw less.

## Measured

One core of a Ryzen 7 4800H laptop, Go 1.27, `go test -bench -cpu 1`, each benchmark alone, five runs:

| Document                                                     | Size   | Time            | Memory  |
| ------------------------------------------------------------ | ------ | --------------- | ------- |
| an ordinary export, 4 000 paths styled by two classes        | 374 KB | 20 to 26 ms     | 5.4 MB  |
| 2 000 classes on each of 60 groups                           | 731 KB | 41 to 44 ms     | 4.4 MB  |
| one rule with 2 000 selectors and about 149 000 declarations | 1 MiB  | 46 to 51 ms     | 15.3 MB |
| `*{...}` on 9 000 elements, refused for its rewritten length | 37 KB  | 13 to 15 ms     | 9.4 MB  |
| a reference bomb, twelve levels of ten `use` each, refused   | 3 KB   | 0.24 to 0.26 ms | 85 KB   |
| an entity bomb, refused at the DOCTYPE                       | 0.3 KB | about 4 µs      | 1 KB    |
| the largest image the defaults allow, 512 KiB, kept          | 699 KB | 16 to 46 ms     | 6.2 MB  |
| one image drawn by 1 676 `use` elements, kept                | 37 KB  | 5.9 to 13 ms    | 1.1 MB  |
| a pattern with an image on 9 000 shapes, refused for its pixels | 252 KB | 41 to 47 ms  | 7.2 MB  |

The third row took 8.8 to 9.2 seconds before a security review found it. The last three rows were measured later, with `AllowRasterImages`, while the machine was busy with other work: the first row took 39 to 60 ms in the same sitting, so read them against that. The benchmarks are in [`bench_test.go`](bench_test.go).

## What it does not do

- It does not render, rasterize, minify or convert.
- It does not keep links, animation or fonts. They are left out, not made safe. Embedded images are left out too, unless `AllowRasterImages` is on, and then only PNG and JPEG data URIs are kept.
- It does not clean what is inside a kept image. Metadata stays, EXIF and its GPS position included, and so does data after the end of the image. It does not decode the pixels, so an image with a sound header and broken data is kept.
- It does not keep WebP, GIF, an SVG inside an `image`, or `feImage`, with any option.
- It does not read HTML. `AcceptMissingNamespace` takes well-formed XML that lacks its namespace, nothing looser.
- It does not fold CSS beyond single selectors (`.a`, `#a`, `path`, `*`) and presentation properties. Compound selectors, at-rules, `transform` and blend modes written in CSS are left out and reported.
- It does not resolve custom properties. `var()` gives its fallback, even when the document defines the property itself.
- It does not read encodings other than UTF-8.
- It does not limit what a drawing costs to render. A very large canvas, blur or number of octaves passes, so a server-side renderer still needs its own limits on time and memory.
- It does not rewrite ids. A page that puts the output inline in its own HTML shares its id space with it. The output is made to be used as an image or handed to a renderer.

## Security

The promise is narrow on purpose: the output holds only names on the lists, no script, no handler, no CSS and no reference outside itself, and the limits hold. A document that breaks that promise is a vulnerability.

It holds with every option on. `AcceptMissingNamespace` changes what is read, never what is written. `AllowRasterImages` adds one name to the lists, `image`, and one kind of link: a data URI that the library decoded from base64, checked against its type and its header, and wrote again, so it is always a PNG or a JPEG that lives inside the document. The promise covers that type, that header and the two image limits. It does not cover the bytes inside the image, which are carried as they are.

Report one through a private security advisory on this repository, not in a public issue. A short input and what came out is enough. What counts, and which versions get a fix, is in [`SECURITY.md`](SECURITY.md).

How it is tested:

- a corpus of known attack payloads and bypass attempts, each with the output it must give;
- every case a security review got through, first as a failing test;
- native fuzzing of the whole path, checking that every name in any output is on the list and that a second pass changes nothing;
- files written by real tools, three charts from Matplotlib and five drawings from Inkscape, Figma and Illustrator, each kept beside the result it should give, in [`testdata/exports`](testdata/exports). A result that changes fails the test;
- the [playground](docs/playground.md) in Chromium, Firefox and WebKit: its hostile examples run no script and ask nothing from outside;
- the same fuzzing with each option on and with both, which also checks that every image in an output is a PNG or a JPEG in the form the library writes, and that a document an option does not concern comes back exactly as it does without the option.

All of it runs on every pull request and on `main`, on Go 1.23 and the latest stable, with the race detector, 60 seconds of each fuzz target and `govulncheck`. The workflow is [`ci.yml`](.github/workflows/ci.yml).

## Licence

Copyright 2026 Vlad-Andrei Minciunescu.

Licensed under the Apache License, Version 2.0. See [`LICENSE`](LICENSE) and [`NOTICE`](NOTICE).
