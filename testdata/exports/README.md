# Exports

Files written by real tools, and what the library should make of each. `TestGivesTheKnownResultForEveryExport` reads every one of them, with the default `Sanitizer` and with every option on, and fails when a result is not the one kept here.

| File                    | Holds                                                                    |
| ----------------------- | ------------------------------------------------------------------------ |
| `name.svg`              | the file as the tool wrote it                                            |
| `name.want.svg`         | the output with the default. Missing when the document is refused        |
| `name.want.txt`         | how many things were left out, then each one, or the error               |
| `name.options.want.svg` | the output with every option on, kept only when it differs               |
| `name.options.want.txt` | the same for what was left out                                           |

## Adding a file

1. Put `name.svg` here, exactly as the tool wrote it.
2. Run `go test -run TestGivesTheKnownResultForEveryExport -update .` from the root of the repository.
3. Read `name.want.txt`. Open `name.svg` and `name.want.svg` side by side and look at them: nothing here draws them for you.
4. Add a row to the table below and commit the file with everything the test wrote.

Add only a drawing you made yourself, or one its author released under CC0, with the author and the page it came from written in the table below. The repository is public: no client's logo, no real brand, no file whose licence is only assumed. A file that carries someone else's work inside it, such as the glyphs of a font, stays out even when the file itself is CC0.

## Where each file comes from

| File                              | Tool              | What it exercises                                                    |
| --------------------------------- | ----------------- | -------------------------------------------------------------------- |
| `matplotlib-bar-chart.svg`        | Matplotlib 3.10.9 | a DOCTYPE, RDF metadata, a `style` element, a hatch pattern, text drawn as paths behind `use` |
| `matplotlib-line-chart-text.svg`  | Matplotlib 3.10.9 | the same, with text kept as `text` and a long `font-family`, markers behind `use`, dashes |
| `matplotlib-heatmap.svg`          | Matplotlib 3.10.9 | an embedded PNG: left out by default, kept with `AllowRasterImages`  |

The three are written by [`generate.py`](generate.py), run from this folder with `python generate.py`. The charts and their numbers are made up there.

They were written on Windows, so their lines end in CR LF. `.gitattributes` keeps every file under `testdata` byte for byte.

## Drawings by other people

Each of these was released by its author under [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/), as its page on Wikimedia Commons said on 2026-12-27. They are here byte for byte as downloaded; the checksums below are of those bytes. CC0 asks for no credit. The authors are named anyway.

| File | Tool | Author | Source | What it shows |
| --- | --- | --- | --- | --- |
| `inkscape-fleet-seal.svg` | Inkscape 1.0 | Arlo James Barnes | [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Interplanet_Space_Fleet_seal.svg) | a seal with 187 gradients and 29 clip paths; 612 editor attributes and the editor's view settings are left out, the drawing is not |
| `figma-traffic-signal.svg` | Figma, by its category on Commons | Designism | [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Traffic_Signal_Components_%28United_States%29.svg) | masks and `text` with `tspan`; `white-space: pre` in `style` is left out, `xml:space` stays |
| `figma-check-mark.svg` | Figma, by its category on Commons | Anpang01 | [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:SVG_Check.svg) | one path of 40 505 bytes, under `MaxAttributeBytes`; nothing is left out |
| `jpeg-in-svg-emblem.svg` | not named in the file | SomeGuy1818 | [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Emblema_conceptual_Compania_Chilena_de_Calcuta.svg) | a JPEG wrapped in an SVG: an empty drawing by default, kept with `AllowRasterImages` |
| `illustrator-feedback-diagram.svg` | Adobe Illustrator | Zirguezi | [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:360-degree_feedback.svg) | a DOCTYPE that declares an entity for an Adobe namespace: the document is refused |

| File | SHA-256 |
| --- | --- |
| `inkscape-fleet-seal.svg` | `e07833f100b0ae875fad0ecf8d537d2da44fce7de47a084baaa313ec5710955c` |
| `figma-traffic-signal.svg` | `ab33637e512c5b01807625e86c117d68dc3c1e553a15e84d79d8ba6d7fc580d9` |
| `figma-check-mark.svg` | `260fe780e68537d1201ba1372a21cc72e994c38361ac54d5f8aa7120265178ac` |
| `jpeg-in-svg-emblem.svg` | `5f43dc8ae02dcb998f4a19a18a8a120ea875721aa84867546be98c8b65537cdd` |
| `illustrator-feedback-diagram.svg` | `8c06b11a23eaacc2c18d2eed3f87164567e65bb72673c318f875667e6d9cc293` |
