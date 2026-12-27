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

Add only a drawing you made yourself. The repository is public: no client's logo, no file under a licence you do not hold.

## Where each file comes from

| File                              | Tool              | What it exercises                                                    |
| --------------------------------- | ----------------- | -------------------------------------------------------------------- |
| `matplotlib-bar-chart.svg`        | Matplotlib 3.10.9 | a DOCTYPE, RDF metadata, a `style` element, a hatch pattern, text drawn as paths behind `use` |
| `matplotlib-line-chart-text.svg`  | Matplotlib 3.10.9 | the same, with text kept as `text` and a long `font-family`, markers behind `use`, dashes |
| `matplotlib-heatmap.svg`          | Matplotlib 3.10.9 | an embedded PNG: left out by default, kept with `AllowRasterImages`  |

The three are written by [`generate.py`](generate.py), run from this folder with `python generate.py`. The charts and their numbers are made up there.

They were written on Windows, so their lines end in CR LF. `.gitattributes` keeps every file under `testdata` byte for byte.

No file from a drawing editor is here yet.
