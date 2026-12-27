// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

const (
	svgNamespace   = "http://www.w3.org/2000/svg"
	xlinkNamespace = "http://www.w3.org/1999/xlink"
	xmlNamespace   = "http://www.w3.org/XML/1998/namespace"
)

const (
	linkAttribute  = "xlink:href"
	spaceAttribute = "xml:space"
)

const (
	rasterElement   = "image"
	undeclaredXlink = "xlink"
)

type valueKind uint8

const (
	kindPlain valueKind = iota
	kindText
	kindID
	kindReference
	kindSpace
	kindTransform
	kindColor
	kindPaint
	kindLocalURL
	kindFontFamily
)

type property struct {
	name string
	kind valueKind
}

var allowedElements = setOf(
	"svg", "g", "defs", "symbol", "use", "switch", "title", "desc",
	"path", "rect", "circle", "ellipse", "line", "polyline", "polygon",
	"text", "tspan", "textPath",
	"linearGradient", "radialGradient", "stop", "clipPath", "mask", "pattern", "marker",
	"filter", "feBlend", "feColorMatrix", "feComponentTransfer", "feComposite",
	"feConvolveMatrix", "feDiffuseLighting", "feDisplacementMap", "feDistantLight",
	"feDropShadow", "feFlood", "feFuncA", "feFuncB", "feFuncG", "feFuncR",
	"feGaussianBlur", "feMerge", "feMergeNode", "feMorphology", "feOffset",
	"fePointLight", "feSpecularLighting", "feSpotLight", "feTile", "feTurbulence",
)

var textElements = setOf("text", "tspan", "textPath", "title", "desc")

var textOnlyElements = setOf("title", "desc")

var paintedElements = setOf(
	"svg", "g", "symbol", "use", "switch",
	"path", "rect", "circle", "ellipse", "line", "polyline", "polygon",
	"text", "tspan", "textPath",
)

var markedElements = setOf("path", "line", "polyline", "polygon")

var linkElements = setOf("use", "linearGradient", "radialGradient", "pattern", "textPath")

var plainAttributes = []string{
	"x", "y", "width", "height", "cx", "cy", "r", "rx", "ry", "x1", "y1", "x2", "y2",
	"d", "points", "pathLength", "viewBox", "preserveAspectRatio", "version",
	"gradientUnits", "spreadMethod", "fx", "fy", "fr", "offset",
	"patternUnits", "patternContentUnits", "clipPathUnits", "maskUnits", "maskContentUnits",
	"markerUnits", "markerWidth", "markerHeight", "refX", "refY", "orient",
	"dx", "dy", "rotate", "textLength", "lengthAdjust", "startOffset", "method", "spacing", "side",
	"filterUnits", "primitiveUnits", "in", "in2", "result", "stdDeviation", "mode", "type",
	"values", "tableValues", "slope", "intercept", "amplitude", "exponent",
	"operator", "k1", "k2", "k3", "k4", "order", "kernelMatrix", "divisor", "bias",
	"targetX", "targetY", "edgeMode", "kernelUnitLength", "preserveAlpha",
	"surfaceScale", "diffuseConstant", "specularConstant", "specularExponent",
	"azimuth", "elevation", "z", "pointsAtX", "pointsAtY", "pointsAtZ", "limitingConeAngle",
	"scale", "xChannelSelector", "yChannelSelector", "radius",
	"baseFrequency", "numOctaves", "seed", "stitchTiles",
	"systemLanguage", "role", "aria-hidden", "aria-labelledby", "aria-describedby",
}

var transformAttributes = []string{"transform", "gradientTransform", "patternTransform"}

var properties = []property{
	{"alignment-baseline", kindPlain},
	{"baseline-shift", kindPlain},
	{"clip-path", kindLocalURL},
	{"clip-rule", kindPlain},
	{"color", kindColor},
	{"color-interpolation", kindPlain},
	{"color-interpolation-filters", kindPlain},
	{"direction", kindPlain},
	{"display", kindPlain},
	{"dominant-baseline", kindPlain},
	{"fill", kindPaint},
	{"fill-opacity", kindPlain},
	{"fill-rule", kindPlain},
	{"filter", kindLocalURL},
	{"flood-color", kindColor},
	{"flood-opacity", kindPlain},
	{"font-family", kindFontFamily},
	{"font-size", kindPlain},
	{"font-stretch", kindPlain},
	{"font-style", kindPlain},
	{"font-variant", kindPlain},
	{"font-weight", kindPlain},
	{"letter-spacing", kindPlain},
	{"lighting-color", kindColor},
	{"marker-end", kindLocalURL},
	{"marker-mid", kindLocalURL},
	{"marker-start", kindLocalURL},
	{"mask", kindLocalURL},
	{"mask-type", kindPlain},
	{"opacity", kindPlain},
	{"overflow", kindPlain},
	{"paint-order", kindPlain},
	{"shape-rendering", kindPlain},
	{"stop-color", kindColor},
	{"stop-opacity", kindPlain},
	{"stroke", kindPaint},
	{"stroke-dasharray", kindPlain},
	{"stroke-dashoffset", kindPlain},
	{"stroke-linecap", kindPlain},
	{"stroke-linejoin", kindPlain},
	{"stroke-miterlimit", kindPlain},
	{"stroke-opacity", kindPlain},
	{"stroke-width", kindPlain},
	{"text-anchor", kindPlain},
	{"text-decoration", kindPlain},
	{"text-rendering", kindPlain},
	{"unicode-bidi", kindPlain},
	{"vector-effect", kindPlain},
	{"visibility", kindPlain},
	{"word-spacing", kindPlain},
	{"writing-mode", kindPlain},
}

var propertyIndex = func() map[string]int {
	index := make(map[string]int, len(properties))
	for i, p := range properties {
		index[p.name] = i
	}
	return index
}()

var attributeKinds = func() map[string]valueKind {
	kinds := make(map[string]valueKind, len(plainAttributes)+len(properties)+len(transformAttributes)+2)
	for _, name := range plainAttributes {
		kinds[name] = kindPlain
	}
	for _, name := range transformAttributes {
		kinds[name] = kindTransform
	}
	for _, p := range properties {
		kinds[p.name] = p.kind
	}
	kinds["id"] = kindID
	kinds["aria-label"] = kindText
	return kinds
}()

var colorFunctions = setOf("rgb", "rgba", "hsl", "hsla")

var transformFunctions = setOf("matrix", "translate", "scale", "rotate", "skewx", "skewy")

func setOf(names ...string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

func kindOf(name string) valueKind {
	switch name {
	case linkAttribute:
		return kindReference
	case spaceAttribute:
		return kindSpace
	}
	return attributeKinds[name]
}
