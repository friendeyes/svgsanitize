# Security policy

## Reporting a vulnerability

Report it in private, through a [security advisory on this repository](https://github.com/friendeyes/svgsanitize/security/advisories/new). Do not open a public issue or a pull request for it: the library is used on uploads from strangers, and a public report is a recipe until a fix is out.

What helps most:

- the input, as short as you can make it;
- the options you used, if not the defaults;
- what came out, and the version or commit you ran.

A fix comes with a test that fails without it, a new release, and a published advisory that credits you unless you ask otherwise.

## What counts as a vulnerability

The promise in the [readme](README.md#security) is the measure. An input that breaks it is a vulnerability:

- an output that holds a name that is not on the lists in [`allow.go`](allow.go);
- an output that holds script, an event handler, CSS, or a reference outside the document;
- with `AllowRasterImages`, an image in the output that is anything but a PNG or a JPEG data URI in the form the library writes, or images that get past `MaxImageBytes` or `MaxImagePixels`;
- with the zero `Options`, a result that differs from the one before the options existed;
- an output that is not well-formed, or that changes when it is sanitized again;
- a document that gets past a limit: more elements, depth, references or bytes than the options allow;
- an input that makes the library panic, or makes its work or memory grow faster than the input.

## What does not

These are limits of the library, written down in the readme under "What it does not do". They are welcome as ordinary issues:

- a drawing that is safe and expensive to render: a very large canvas, blur or number of octaves;
- a drawing that lost something it should have kept, or that is refused although it is harmless;
- what is inside the bytes of a kept image: metadata, or data after its end. `AllowRasterImages` carries them and says so;
- anything in a renderer, a browser or the application that uses the output.

## Supported versions

| Version                 | Fixed                        |
| ----------------------- | ---------------------------- |
| the latest `v1` release | yes                          |
| older `v1` releases     | no, move to the latest `v1`  |

`v1` keeps its API, so the latest release is always a drop-in update.
