# svgsanitize

A Go library that takes an SVG nobody trusts and returns one that is safe for every consumer: a browser, a stylesheet that carries it as a data URI, a server-side renderer, a PDF generator.

A browser draws an SVG used as an image in a static mode, whatever the file contains. A server-side renderer gives no such promise. So the file itself has to be safe.

Standard library only.

## Install

```
go get github.com/friendeyes/svgsanitize
```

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

To refuse a file instead of changing it, use `Check`. It returns the same report and the same error, and no document:

```go
report, err := svgsanitize.Check(upload)
if err != nil || !report.Clean() {
	return errors.New("this file cannot be used as it is")
}
```

A report that is not clean does not always mean the drawing changed. Editor data in another namespace is reported too, under the reason `foreign namespace`. Filter by `Reason` when that matters.

Other limits:

```go
sanitizer := svgsanitize.New(svgsanitize.Options{MaxInputBytes: 4 << 20, MaxElements: 50_000})
output, report, err := sanitizer.Sanitize(upload)
```

## What it does

- **An allowlist, never a denylist.** Nothing is looked for by name to remove. What is not on the list is not written out.
- **The output is written from what was parsed.** No byte of the input is copied through unread.
- **No script, no event handler, no CSS, no reference outside the document.** Links and `url()` are kept only when they point at an id inside the same document. Schemes are never inspected, so there is no scheme check to get around.
- **CSS becomes attributes.** A `style` element with class, id or element selectors, and `style` attributes, are folded into presentation attributes by the rules of the cascade. The output holds no `style` and no `class`, so a renderer that reads CSS and one that does not draw the same thing.
- **Lists drop, limits refuse.** Something that is not on a list is left out and reported. A document that is over a limit, not well-formed or not SVG is refused whole.
- **Stable.** Sanitizing the output again returns the same bytes and an empty report.

Left out, with everything inside them: `script`, `foreignObject`, `image`, `feImage`, every animation element, `metadata`, font elements, and anything outside the SVG namespace. A link (`a`) loses its address and becomes a plain group, so what it wraps stays in the drawing. `var(--name, fallback)` is read as its fallback. A DOCTYPE that declares entities is refused, not skipped.

The lists are in [`allow.go`](allow.go). The full rules are in [`docs/spec.md`](docs/spec.md).

## Limits

| Option                | Default | Refuses                                                            |
| --------------------- | ------- | ------------------------------------------------------------------ |
| `MaxInputBytes`       | 1 MiB   | a longer input, and a document that would be longer once rewritten |
| `MaxElements`         | 10 000  | more elements, counted whether kept or dropped                     |
| `MaxDepth`            | 64      | deeper nesting                                                     |
| `MaxAttributeBytes`   | 256 KiB | a longer attribute value, or a longer value in a style rule        |
| `MaxSelectors`        | 2 000   | more selectors across all `style` elements                         |
| `MaxRenderedElements` | 100 000 | references that expand to more elements than this when drawn       |
| `MaxReferenceDepth`   | 16      | a longer chain of references                                       |

A reference cycle is refused at any size.

## Measured

One core of a Ryzen 7 4800H laptop, Go 1.27, `go test -bench`, each benchmark alone, five runs or more:

| Document                                                       | Size   | Time            | Memory |
| -------------------------------------------------------------- | ------ | --------------- | ------ |
| an ordinary export, 4 000 paths styled by two classes          | 374 KB | 18 to 23 ms     | 5.4 MB |
| worst case for the cascade, 2 000 classes on each of 60 groups | 731 KB | 41 to 58 ms     | 5.3 MB |
| `*{...}` on 9 000 elements, refused for its rewritten length   | 37 KB  | 12 to 15 ms     | 9.2 MB |
| a reference bomb, twelve levels of ten `use` each, refused     | 3 KB   | 0.26 to 0.33 ms | 73 KB  |
| an entity bomb, refused at the DOCTYPE                         | 0.3 KB | about 4 µs      | 1 KB   |

The benchmarks are in [`bench_test.go`](bench_test.go).

## What it does not do

- It does not render, rasterize, minify or convert.
- It does not keep embedded images, links, animation or fonts. They are left out, not made safe.
- It does not fold CSS beyond single selectors (`.a`, `#a`, `path`, `*`) and presentation properties. Compound selectors, at-rules, `transform` and blend modes written in CSS are left out and reported.
- It does not read encodings other than UTF-8.
- It does not limit what a drawing costs to render. A very large canvas, blur or number of octaves passes, so a server-side renderer still needs its own limits on time and memory.
- It does not rewrite ids. A page that puts the output inline in its own HTML shares its id space with it. The output is made to be used as an image or handed to a renderer.

## Licence

Apache-2.0. See [`LICENSE`](LICENSE).
