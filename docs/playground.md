# Playground

Status: approved by the owner on 2026-12-27, from a short spec, without a grill.

A page on GitHub Pages, at `https://svgsanitize.friendeyes.com/`, where a visitor pastes an SVG and sees at once what the library makes of it. The library runs in the visitor's browser as WebAssembly. There is no server, no analytics, and nothing is uploaded; the page says so.

## Use cases

- P1. Paste or type an SVG. The page shows the output as text, a preview of the output, and what was left out as a table: kind, name, reason, line, column, with the count that is not listed.
- P2. Pick an example: eight hostile ones and a clean one.
- P3. Turn `AllowRasterImages` and `AcceptMissingNamespace` on and off. Both are off at the start. The result follows.
- P4. A refused document shows its error, with no output and no preview.
- P6. A document over a limit: the page keeps the library's reason and adds that the limit is a default, which `Options` can change. An input over the page's own 2 MiB: the page says that the library takes more through `MaxInputBytes`. Both link to "Limits" in the readme. A reference cycle has the same error as a limit and no option accepts it, so nothing is added there.
- P5. The page shows the version of the library it was built from: the release tag alone, such as `v1.1.1`, when no file of the library differs from that tag. When `main` carries library changes that no tag holds yet, it shows the long form, such as `v1.1.1-3-g1a2b3c4`, so it never claims a release it is not.

## Edge cases

- PE1. Empty input: the empty state, nothing runs.
- PE2. Typing: the page waits 300 ms after the last change. Only the result of the latest input is shown; one run is in the worker at a time.
- PE3. A paste or a drop over 2 MiB is refused before it reaches the box, and the box itself holds at most 2 097 152 characters. The page counts bytes of UTF-8, as the library does, so text outside ASCII reaches the limit with fewer characters, and an input over it is not run. The library's own limit, 1 MiB, is what a visitor sees for anything between the two.
- PE4. A report of 1 000 rows scrolls inside its own region, and so does a long output.
- PE7. Long lines stay on one line, in the input box and in the output, and scroll sideways. Wrapping 2 MiB of one word stalled WebKit for seconds: the tests on it took about 7 seconds there, and under 2 without wrapping.
- PE8. On a phone the report table keeps its words whole and scrolls sideways in its region.
- PE5. A drawing with no size, or a white one: the preview is a fixed box on a checkerboard, the drawing scaled to fit.
- PE6. The box always holds text, so the input is always UTF-8. Other encodings cannot be tried here.

## Failure modes

- PF1. The WebAssembly does not load, or takes over 30 seconds: an error with a "Try again" button. What was typed stays.
- PF2. A run takes over 5 seconds: the worker is stopped and a new one started, and the page says so. The library's limits should make this unreachable; it is the second line.
- PF3. The worker fails on an input: the same as PF2.
- PF4. The browser cannot draw the output: the page says so. That would be a finding about the library.
- PF5. An old page with a new WebAssembly, or the reverse: every file is asked for with the build in its address, the icons aside.

## Security

- The input is shown only as the value of a `textarea`. It is never rendered and never put into the page as markup.
- What the page says about limits, and its links, are fixed text in `index.html`, shown or hidden. Nothing from the input goes into them.
- The preview is an `img` whose source is a blob URL of the library's output. Nothing is drawn inline.
- Every name and message that comes from the input is written with `textContent`.
- The policy is in a `meta` tag: `default-src 'none'; script-src 'self' 'wasm-unsafe-eval'; worker-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' blob:; connect-src 'self'; base-uri 'none'; form-action 'none'`. `img-src 'self'` is there for the favicon and `font-src 'self'` for the typeface, both files of the page itself.
- The library runs in a Web Worker, so a long run never blocks the page.
- The hostile examples are served as `.txt`. Opened on its own, one of them is text, not a drawing that runs.

What the hosting does not let the page do:

- GitHub Pages sends no headers of its own choosing, so there is no `frame-ancestors`: the page can be framed by another site.
- A worker loaded from a file takes its policy from that file's headers, which are none. The worker runs only this repository's code, and the browser tests check that no request leaves the origin.
- The library does not bound what a drawing costs to draw. A heavy output can make the preview slow.

## Load

Static files only: a visitor costs one download. The WebAssembly is 3.3 MB, 0.95 MB compressed with gzip, measured on Go 1.27.5. Whether GitHub Pages compresses it is not verified.

## Out of scope

- File upload and drag and drop of files, copy and download buttons, links that share an input.
- Controls for the numeric limits.
- A custom domain.
- A mode switch: the page follows the system's light or dark setting.
- The site's footer, for now.

## Look

The page takes its look from friendeyes.com: the header with the name, "by friendeyes" leading to friendeyes.com and the links on the right, the blue glow behind the page, yellow on black in dark mode, the rounded panels, and Alan Sans in two weights. Unlike the site, which is dark only, it keeps a light mode: blue on white.

The heading is "Playground". The tab title, the description and the reference badge say it is for Go. Under the heading, a yellow banner as wide as the two panels says what the page does and shows the version, with nothing to click in it. The header's GitHub button is yellow too and carries the GitHub logo. The space above the banner equals the space under it. Links that leave the page open in a new tab. The reference link is the Go Reference badge that pkg.go.dev gives for linking to a package's documentation, kept as a file of the page, `playground/web/go-reference.svg`, unchanged. The bare Go logo is not used: Go's trademark guidelines ask for permission for it.

Alan Sans is served from the page's own files, `playground/web/fonts`, with its licence beside it (SIL Open Font License 1.1).

The friendeyes mark stands beside the name and is the page's icon, on the owner's word of 2026-12-27. `playground/web/friend.svg` and the `playground/web/favicon` files are friendeyes' mark: the Apache-2.0 licence of this repository grants no right to it.

## Found by search engines and agents

The page carries a description, a canonical address, Open Graph fields and a JSON-LD graph: friendeyes, the playground and the library's source. Beside it are `robots.txt`, `sitemap.xml` and `llms.txt`.

The icon is served as ICO, PNG and SVG, all drawn from `favicon.svg`. Google Search does not list SVG among the formats it reads, and asks for an address that does not change, so the icons carry no build in theirs.

The page's address is `https://svgsanitize.friendeyes.com/`, the owner's choice of 2026-12-27: a host of its own, so `robots.txt` and `llms.txt` sit at its root, where a crawler looks for them. The custom domain is a setting of GitHub Pages and a DNS record, both the owner's; the address GitHub gives the page, `friendeyes.github.io/svgsanitize/`, then leads to it. There is no share image yet.

## Layout

- `playground/` is its own Go module, so the library's module stays standard library only and does not carry the page.
- `playground/bridge` turns one call of the library into what the page shows, with its tests. `playground/wasm` is the entry point, built with `GOOS=js GOARCH=wasm`.
- `playground/web` holds the static files. `playground/build.sh` builds `playground/dist` with the `wasm_exec.js` of the Go that compiled it.
- `playground/tests` holds the browser tests, with Playwright through pnpm.
- `.github/workflows/pages.yml` builds and publishes on every push to `main`. `ci.yml` runs the browser tests on every pull request.
- `playground/version.sh` says which version the page shows, and `playground/version_test.sh` checks it on a throwaway repository. A tag is not a push to `main`: after a new tag, start the Pages workflow once by hand (`gh workflow run pages.yml --ref main`) so the page shows it.

## Tests

In Chromium, Firefox and WebKit:

- every hostile example: no script runs, no dialog opens, no request leaves the origin, nothing from the input is in the page as markup (P1, P2);
- the report table, row by row (P1); a refused document (P4); both options (P3); the clean example;
- typing and emptying the box (PE1, PE2); the paste limit, the box's own limit and the library's refusal under it (PE3). The paste test builds its own paste event, which WebKit does not allow, so it runs in Chromium and Firefox;
- a worker that does not answer is stopped after 5 seconds and the page recovers (PF2); a WebAssembly that does not load, and "Try again" (PF1);
- what is added to a refusal by a limit, and to an input over 2 MiB, and that nothing is added to a cycle or to any other refusal (P6);
- the policy stops an inline script and an outside image;
- an example opened on its own is served as text;
- WCAG 2.2 AA with axe, empty, with a result and with an error, in light and in dark;
- nothing spills sideways and the table's headings stay on one line at 375, 768 and 1 280 pixels, in light and in dark, with a screenshot kept of each;
- a megabyte in one word is sanitized and shown, and the page still answers (PE7);
- the header says "svgsanitize by friendeyes" and leads to friendeyes.com, and its GitHub button is yellow with the logo drawn; the banner is yellow, as wide as the panels, with nothing to click, and as far from the title as from the panels; the links that leave open in a new tab;
- the description, the canonical address, the JSON-LD graph, and `robots.txt`, `sitemap.xml` and `llms.txt`; the typeface is drawn from the page's own files, in both weights;
- the keyboard reaches every link and control in order, with a visible focus. Not in WebKit, where Tab skips buttons unless a system setting is on.
