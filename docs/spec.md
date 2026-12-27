# svgsanitize

Status: decided, 2026-12-27. Amended the same day after a security review. No open questions.

## What it is

A Go library that takes an SVG document nobody trusts and returns one that is safe for every consumer: a browser, a stylesheet that carries it as a data URI, a server-side renderer, a PDF generator.

A browser draws an SVG used as an image in a static mode, whatever the file contains. A server-side renderer gives no such promise and may follow references. So the document itself has to be safe, not the place it is shown in.

## Decisions

1. An allowlist, never a denylist. Nothing is looked for by name to remove. What is not on the list is not written out.
2. The output is written by the library from what it parsed. No byte of the input is copied through unread. A caller stores what the library wrote, never what was uploaded.
3. After sanitizing, the document has no script, no event handler, no CSS and no reference outside itself.
4. CSS is folded into presentation attributes. The output never holds a `style` element, a `style` attribute or a `class` attribute, so every consumer reads the same thing.
5. Lists drop, limits refuse. Something that is not on a list is left out and reported. A document that is over a limit, not well-formed, or not SVG is refused whole, with an error.
6. No rendering, no rasterizing, no minifying, no other image format.
7. Standard library only.

## API

```go
func Sanitize(input []byte) (output []byte, report Report, err error)
func Check(input []byte) (report Report, err error)

func New(options Options) *Sanitizer
func (s *Sanitizer) Sanitize(input []byte) ([]byte, Report, error)
func (s *Sanitizer) Check(input []byte) (Report, error)
```

- `Sanitize` returns the rewritten document and what was left out.
- `Check` does the same work and returns only the report and the same error, for a caller that prefers to refuse a file rather than change it.
- The package functions use the default limits. `New` takes other limits.
- On an error there is no output and the report is empty.
- A `Sanitizer` holds only its limits and is safe for concurrent use.

### Report

```go
type Report struct {
	Removals []Removal
	Omitted  int // removals past MaxReportedRemovals, counted and not listed
}

type Removal struct {
	Kind   Kind   // element, attribute, text, declaration, rule, instruction, doctype
	Name   string // the element, attribute, property, selector or target left out
	Reason Reason
	Line   int    // of the element it belongs to, 1-based
	Column int    // in bytes, 1-based
}
```

| Reason               | Meaning                                                              |
| -------------------- | -------------------------------------------------------------------- |
| `not allowed`        | not on the list                                                      |
| `foreign namespace`  | an element or attribute outside the SVG namespace, such as editor data |
| `external reference` | a link or `url()` that points outside the document                   |
| `unsafe value`       | a value that is not made of the tokens its attribute may hold        |
| `unsupported style`  | CSS that cannot be folded into an attribute                          |
| `duplicate id`       | an `id` already taken by an earlier element                          |

Removals come in document order. A name longer than 64 bytes is cut. A report lists at most `MaxReportedRemovals` removals, the first ones found; `Omitted` counts the rest, so a hostile file cannot make its report many times larger than itself. A name is text from the input: a caller that shows it escapes it like any other untrusted text. Not reported, because nothing a person sees changes: comments, the XML declaration, namespace declarations, and the `class` and `style` attributes once folded.

### Errors

| Error           | When                                                                                                   |
| --------------- | ------------------------------------------------------------------------------------------------------ |
| `ErrTooLarge`   | the input is longer than `MaxInputBytes`, checked before anything is parsed                            |
| `ErrMalformed`  | not well-formed XML, not UTF-8, an unknown entity, a duplicate attribute, a second root, text outside the root |
| `ErrEntities`   | a DOCTYPE with an internal subset, where entities are declared                                         |
| `ErrNotSVG`     | the root is not `svg` in the SVG namespace, or the input is empty                                      |
| `ErrTooComplex` | over a limit on elements, depth, attribute length, selectors, references or rewritten length, or a reference cycle |

Errors wrap these values with detail and are tested with `errors.Is`.

### Limits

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

A zero or negative option takes its default. There is no way to switch a limit off.

## Parsing

- `encoding/xml`, `Strict` left on, `Decoder.Entity` never set. It resolves no external entity and knows only the five predefined ones.
- A UTF-8 byte order mark is skipped. The input must be valid UTF-8.
- A DOCTYPE with an internal subset is refused. A DOCTYPE without one, as older exports carry, is left out and reported.
- The XML declaration is accepted. Any other processing instruction is left out and reported.
- Comments are left out.
- The root must be `svg` in the SVG namespace. A prefix bound to that namespace counts; the output is written without prefixes.

## What is kept

### Elements

Only elements in the SVG namespace, and only these:

- structure: `svg`, `g`, `defs`, `symbol`, `use`, `switch`, `title`, `desc`;
- shapes: `path`, `rect`, `circle`, `ellipse`, `line`, `polyline`, `polygon`;
- text: `text`, `tspan`, `textPath`;
- paint servers and clipping: `linearGradient`, `radialGradient`, `stop`, `clipPath`, `mask`, `pattern`, `marker`;
- filters: `filter` and the primitives `feBlend`, `feColorMatrix`, `feComponentTransfer`, `feComposite`, `feConvolveMatrix`, `feDiffuseLighting`, `feDisplacementMap`, `feDistantLight`, `feDropShadow`, `feFlood`, `feFuncA`, `feFuncB`, `feFuncG`, `feFuncR`, `feGaussianBlur`, `feMerge`, `feMergeNode`, `feMorphology`, `feOffset`, `fePointLight`, `feSpecularLighting`, `feSpotLight`, `feTile`, `feTurbulence`.

An element that is not on the list is left out with everything inside it. So `script`, `foreignObject`, `image`, `feImage`, every animation element, `metadata` and the font elements never reach the output.

`a` is the one element that is rewritten: it is written as `g`, or as `tspan` inside `text`, `tspan` and `textPath`, with the attributes a `g` may keep. What a link wraps is part of the drawing; the link itself is not, and its `href` is left out and reported.

`style` is read, folded and never written.

### Attributes

Only attributes without a namespace that are on the list, plus `xlink:href` and `xml:space`. Each attribute has a kind, and its value must be made of what that kind may hold:

| Kind        | May hold                                                                                         | Attributes                                                           |
| ----------- | ------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------- |
| plain       | ASCII letters, digits, whitespace and `. , + - % _`                                              | geometry, units, filter parameters, most presentation attributes     |
| id          | letters, digits and `_ - . :`                                                                    | `id`                                                                 |
| reference   | `#` and an id                                                                                    | `href`, `xlink:href`                                                 |
| transform   | plain tokens and the functions `matrix`, `translate`, `scale`, `rotate`, `skewX`, `skewY`        | `transform`, `gradientTransform`, `patternTransform`                 |
| colour      | plain tokens, a hex colour of 3, 4, 6 or 8 digits, and the functions `rgb`, `rgba`, `hsl`, `hsla` | `color`, `stop-color`, `flood-color`, `lighting-color`               |
| paint       | a colour, or `url(#id)`                                                                          | `fill`, `stroke`                                                     |
| local URL   | plain tokens, or `url(#id)`                                                                      | `clip-path`, `mask`, `filter`, `marker-start`, `marker-mid`, `marker-end` |
| font family | letters, digits, whitespace and `, - _ .`; the quotes around a name are not written              | `font-family`                                                        |
| text        | anything; it is escaped when written                                                             | `aria-label`                                                         |
| space       | `default` or `preserve`                                                                          | `xml:space`                                                          |

The full lists are in `allow.go`, which is the only place they are written.

- Links. `href` and `xlink:href` are kept only on `use`, `linearGradient`, `radialGradient`, `pattern` and `textPath`, and only when the value is `#id`. Schemes are never inspected. Both spellings are read, `href` wins when both are present, and the output always writes `xlink:href`, which every renderer reads.
- `url()` is only ever written back as `url(#id)`. Quotes and spaces inside it are not copied.
- `#` is read only as the start of a hex colour, and `/` only between the arguments of a function. So `mask="#m"`, which some renderers read as a reference, is unsafe.
- No quote reaches an attribute other than `aria-label`. `font-family` loses the quotes around its names, since some renderers pass the value on to another language.
- A function that is not named above, a backslash, a quote, or any other character makes the whole attribute unsafe, and it is left out.
- Event handlers, `xml:base`, and every attribute of another namespace are simply not on the list.

### Text

Text is kept inside `text`, `tspan`, `textPath`, `title` and `desc`, and escaped when written. Elsewhere whitespace is kept as it is, and any other text is left out and reported. Empty text, such as an empty CDATA section, is not kept.

`title` and `desc` hold only text. An element inside one is left out and reported: an HTML parser reads their content by its own rules, and a `title` in there would swallow the page that carries the drawing inline.

## CSS

CSS never reaches the output. What it says is folded into presentation attributes.

- Read from `style` elements, wherever they sit in the document, and from `style` attributes.
- A `style` element whose `type` is not `text/css`, or whose `media` is not `all` or `screen`, is left out whole and reported.
- A rule is folded when its selector is one class (`.a`), one id (`#a`), one element name (`path`) or `*`. A comma list is read selector by selector.
- Anything else is left out and reported: compound and descendant selectors, pseudo-classes, attribute selectors, every at-rule (`@import`, `@media`, `@font-face`), custom properties.
- `var(--name, fallback)` is read as its fallback, in a declaration or in an attribute, and the fallback is then checked like any other value. No custom property is ever defined in the output, so the fallback is what a renderer would draw. `var()` without a fallback is left out.
- A declaration is folded when its property is a presentation attribute on the list and its value passes the check of that attribute's kind. `transform`, `mix-blend-mode` and other properties that have no presentation attribute, or another syntax as one, are left out and reported.
- The winner for each property on each element follows the cascade: an important declaration in a `style` attribute, then an important one in a rule, then a `style` attribute, then rules by specificity (id, class, element, `*`) and by order, then the presentation attribute already on the element.
- A declaration that was left out does not take part. The next one in line wins.
- A rule for `a` lands on what the link is written as. A rule for `g` or `tspan` does not land on a link.
- A folded value replaces the attribute where it stood. New attributes are added after the existing ones, in alphabetical order.

Because no CSS is ever written, how this reader splits a stylesheet can cost fidelity but not safety: a value only reaches the output as an attribute that passed its check.

## References inside the document

- A reference to an id that does not exist is kept. It draws nothing.
- When two elements carry the same `id`, the first keeps it. The others lose the attribute, reported.
- Every reference, a link or a `url(#id)`, is an edge between elements. A cycle through these edges and the document tree is refused: an element that draws itself, directly or through others, has no drawing.
- The number of elements a renderer would draw once every reference is followed is counted. Above `MaxRenderedElements` the document is refused. This stops a small file that doubles itself at every level.
- `fill`, `stroke` and the three marker properties are inherited, so they are followed where they are drawn, not where they are written. Every element that can be painted (`svg`, `g`, `symbol`, `use`, `switch`, the shapes and the text elements) draws the paint servers it inherits, once each. A `path`, `line`, `polyline` or `polygon` draws its start and end markers once and its middle marker once per vertex, counted from above: every number and every command letter of `d` or `points` is taken as a vertex.
- What a `use` draws inherits from the `use`. So the `use` is charged the paint servers and markers it inherits once more for every element behind it that takes them.
- A value replaces what is inherited only when it is exactly `none`, `currentColor`, a hex colour of 3 or 6 digits, or one `url(#id)`. Any other value may be invalid to a renderer, which then falls back to the inherited one, so both are counted.
- `context-fill` and `context-stroke` take the paint of the element that draws a marker or a `use`. When what is drawn holds one of them, each of its elements is counted twice more for every paint server of that element.
- These counts are upper bounds. A drawing close to the limit can be refused although a renderer would draw less.
- A chain of references longer than `MaxReferenceDepth` is refused.

## Writing

- The root is written as `<svg xmlns="http://www.w3.org/2000/svg">`, with `xmlns:xlink` only when a link is kept.
- No XML declaration, no DOCTYPE, no comment, no processing instruction, no prefix other than `xlink:` and `xml:`.
- Attributes keep the order they had. In an attribute value, a tab or a line break is written as a space. In text, a carriage return is written as a line feed.
- An element with nothing inside is written self-closed.
- In an attribute value both quotes are written as character references, so a caller that swaps the quotes around an attribute cannot end it early.
- The output is never longer than `MaxInputBytes`. Folding styles and escaping text can make a document grow; one that would grow past the limit is refused. So what was stored can always be sanitized again.
- Sanitizing the output again returns the same bytes and an empty report.

## Use cases

- U1. A logo drawn with shapes, gradients, clip paths, masks, filters and local `use` comes back with the same content and an empty report.
- U2. An export that keeps its colours in a `style` element with classes comes back with those colours as attributes.
- U3. An export that keeps its colours in `style` attributes and carries editor data in other namespaces comes back with the colours as attributes; the editor data is left out and reported as foreign namespace.
- U4. A hostile file comes back without its script, handlers, `foreignObject`, links, embedded images, animation and outside references, each reported, and with the rest of its drawing.
- U5. `Check` returns the report `Sanitize` would, and nothing else.
- U6. A caller sets its own limits.
- U7. Sanitizing twice gives the same bytes as sanitizing once.

## Edge cases

- E1. A byte order mark, an XML declaration and comments are accepted, not written and not reported.
- E2. A DOCTYPE without an internal subset is left out and reported.
- E3. `href` and `xlink:href` on one element: `href` wins, in either order.
- E4. A root in the SVG namespace through a prefix is written without it.
- E5. Text outside the text elements is left out; whitespace stays.
- E6. A second element with the same `id` loses it.
- E7. The cascade order above, case by case.
- E8. CSS that cannot be folded is left out and the next declaration in line wins.
- E9. A `style` element of another type or medium is left out whole.
- E10. Tabs and line breaks in an attribute become spaces; a carriage return in text becomes a line feed.
- E11. A reference to a missing id is kept.
- E12. Markup inside a CDATA section of `title` is written as escaped text.
- E13. `url()` with quotes, spaces or upper case is written as `url(#id)`.
- E14. A link around shapes becomes a `g`, a link inside text becomes a `tspan`; both keep what they wrap and lose the `href`.
- E15. `var()` with a fallback gives the fallback, nested or not; without one the value is left out.
- E16. An element inside `title` or `desc` is left out; the text around it stays.
- E17. An empty CDATA section leaves nothing, and the element is written self-closed.
- E18. An apostrophe in an attribute is written as `&#39;`.
- E19. `mask="#m"`, `fill="#zz"` and a `/` outside a function are unsafe values.
- E20. `font-family` comes out without quotes.
- E21. A rule for `a` lands on the `g` or `tspan` the link becomes.
- E22. A report past `MaxReportedRemovals` lists that many and counts the rest.

## Failure modes

- F1. Input longer than `MaxInputBytes`: `ErrTooLarge`, before parsing.
- F2. Not well-formed, not UTF-8, another encoding declared, an unknown entity, a duplicate attribute, a second root, text outside the root: `ErrMalformed`.
- F3. A DOCTYPE with an internal subset, which is where entity bombs and external entities are declared: `ErrEntities`.
- F4. A root that is not `svg` in the SVG namespace, or an empty input: `ErrNotSVG`.
- F5. More elements, deeper nesting, a longer attribute or style value, more selectors than the limits, or a document longer than `MaxInputBytes` once rewritten: `ErrTooComplex`.
- F6. A reference cycle, references that expand past `MaxRenderedElements`, or a chain longer than `MaxReferenceDepth`: `ErrTooComplex`. Inherited paint servers and markers count: a pattern on a group is drawn by every shape in it, a marker at every vertex, and a group painted with a pattern it contains is a cycle.
- F7. No input makes the library panic, and every output it returns holds only names on the lists.

## Load

- The library does no I/O, starts no goroutine and keeps no state between calls.
- Work and memory must grow in step with the input, never faster. Four places could break that, and each has its own guard: the cascade (a rule keeps one declaration per property before it is merged into its selectors, and each selector keeps one entry per property, so the work is the declarations plus the selectors times the properties), references (counted, not followed), attribute checks (one pass per value), and the output (a rule such as `*{...}` lands on every element, so the cascade and the writer both stop once the document is past `MaxInputBytes`).
- The report holds one entry per thing left out, up to `MaxReportedRemovals`. An entry is many times larger than the two bytes that can cause it, which is why the list is capped.
- At a thousand times today's input the byte limit refuses the document before any work is done. A caller that raises the limits pays in proportion.
- Benchmarks in `bench_test.go` measure an ordinary document, many classes on many elements, one rule with many selectors and declarations, a rule that lands on every element, a reference bomb and an entity bomb. A number is quoted only once it was measured.

## Out of scope

- Rendering, rasterizing, minifying, optimising, converting to or from another format, compressed SVG.
- Embedded images, links, animation, scripts, fonts, `foreignObject`, `metadata`. They are left out, not made safe.
- What a drawing costs to render. Values are checked for what they are made of, not for how large they are: a very large canvas, blur, number of octaves or a very small pattern tile passes. A renderer still needs its own limits on time and memory.
- External stylesheets, and CSS beyond single selectors and presentation properties. Custom properties are not resolved; only the fallback of `var()` is used.
- Encodings other than UTF-8.
- Repairing a drawing that is not valid SVG. A value that passes its check may still mean nothing to a renderer.
- Rewriting ids. They are kept as written, so a page that puts the output inline in its own HTML shares its id space with it. The output is made to be used as an image or handed to a renderer.
- A streaming API and a command line tool.

## Tests

Each scenario above has a test named after what it checks, in `sanitize_test.go`, `css_test.go`, `payloads_test.go`, `limits_test.go`, `findings_test.go` and `fuzz_test.go`:

- a corpus of known SVG attack payloads, each asserted gone (U4, F3);
- sanitizing twice equals sanitizing once, on the corpus and the samples (U7);
- every element and attribute name in any output is on the list, on the corpus and under native fuzzing of the whole path (F7);
- entity and reference bombs stop at the limits (F3, F6), with benchmarks that time them;
- what a security review got through, each case first as a failing test: inherited paint and marker bombs, cycles through inheritance, a style rule that multiplied the work, and E16 to E22.
