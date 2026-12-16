package extract

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/PVKonovalov/slddoc/internal/model"
	"github.com/PVKonovalov/slddoc/internal/render"
	"github.com/PVKonovalov/slddoc/internal/svgtree"
)

// Report summarizes one Extract call: what was captured, and, for
// visibility rather than silent data loss, what the source SVG contained
// that v1 doesn't understand yet.
type Report struct {
	Elements       int
	Connectors     int
	Labels         int
	DigitalDevices int
	BarInstruments int
	Nodes          int
	// Skipped counts top-level nodes with a data-type code Extract does not
	// (yet) support, keyed by that code (e.g. "310" for a decorative container).
	Skipped map[string]int
	// Failed lists the ids of elements that matched a known data-type but
	// whose geometry didn't parse (e.g. a transformer with other than two
	// windings).
	Failed []string
	// DuplicateIDs lists the ids the source gave to several items (a Powerflow arrow and its reading share one, say)
	// with the id each holder was given, the first keeping its own.
	DuplicateIDs []model.DuplicateGroup
}

// elementDataTypes are the xsde2svg ObjectType codes this package's v1
// extractor understands. Everything else is counted in Report.Skipped
// rather than causing an error, per this package's doc comment.
var elementDataTypes = map[string]bool{
	"7": true, "21": true, "22": true, "23": true, "24": true, "28": true,
	"41": true, "42": true, "43": true, "54": true, "71": true, "162": true,
	"49": true, "47": true, "31": true, "33": true, "34": true, "35": true,
	"203": true, "388": true, "106": true, "320003": true, "37": true,
	"397": true, "29": true, "76": true, "154": true, "168": true,
	"172": true, "173": true, "14": true, "55": true, "52": true, "51": true,
	"164": true, "3": true, "2": true, "4": true, "56": true, "398": true,
	"385": true, "386": true, "32": true, "146": true, "113": true, "302": true, "310": true, "319": true, "11": true, "335": true, "292": true, "1": true, "16": true, "9": true, "26": true,
	"320001": true,
	"320002": true,
	"320007": true,
	"10":     true,
	"83":     true,
	"312":    true, "313": true,
	"399":    true,
	"6":      true,
	"156":    true,
	"157":    true,
	"163":    true,
	"166":    true,
	"174":    true,
	"175":    true,
	"39":     true,
	"360":    true,
	"389":    true,
	"38":     true,
	"19":     true,
	"103":    true,
	"102":    true,
	"130":    true,
	"60":     true,
	"320006": true,
	"50":     true,
	"44":     true,
	// This editor's own CIM symbols.
	"330001": true, "330002": true, "330003": true, "330004": true, "330005": true,
}

// twoPortShapes maps a two-terminal shape code (see parseTwoPortDevice) to
// its real-world equipment class.
var twoPortShapes = map[string]model.Class{
	"41": model.ClassBreaker, "43": model.ClassBreaker,
	"42": model.ClassLoadBreakSwitch,
	"71": model.ClassDisconnector, "162": model.ClassDisconnector, "49": model.ClassDisconnector, "320006": model.ClassDisconnector,
	"33":     model.ClassChokeCoil,
	"34":     model.ClassCurrentTransformer,
	"35":     model.ClassSurgeArrester,
	"29":     model.ClassSurgeArrester,
	"203":    model.ClassFuse,
	"154":    model.ClassFuse,
	"388":    model.ClassCapacitor,
	"37":     model.ClassReactor,
	"76":     model.ClassStarter,
	"14":     model.ClassNonIntersection,
	"51":     model.ClassChassis,
	"56":     model.ClassCableConnector,
	"32":     model.ClassCableJoint,
	"146":    model.ClassPowerPole,
	"156":    model.ClassResistor,
	"330004": model.ClassTwoTerminalBox,
	"330005": model.ClassAcDcConverter,
}

// unrecognizedShapeName gives a human-readable name for an xsde2svg
// ObjectType code this package's v1 extractor doesn't (yet) turn into a
// real Element — addMissingLabel's own fallback when ShapeName (every
// code this package *does* render, keyed the same way) doesn't have one
// either, i.e. every code Report.Skipped can report. English names taken
// from the xsde2svg catalog's own object-type list, not derived from
// anything in this package.
var unrecognizedShapeName = map[string]string{
	"10":     "Connector",
	"39":     "Synchronous motor",
	"44":     "Knife switch",
	"60":     "Zone division",
	"71":     "Railway connection/disconnector",
	"83":     "Connector arrow",
	"102":    "Panel/board",
	"130":    "Device",
	"146":    "Power pole",
	"302":    "Window icon",
	"310":    "Container",
	"319":    "Small window",
	"320":    "Custom element",
	"391":    "RTF text",
	"3206":   "Railway connection/disconnector (arc-extinguishing contacts)",
	"320006": "Arc-extinguishing contact",
}

// ObjectTypeName returns a human-readable English name for an xsde2svg
// ObjectType (data-type) code — whether one this package renders
// (ShapeName) or one Extract only reports in Report.Skipped
// (unrecognizedShapeName) — or "" when neither table knows it. Lets a
// caller presenting a Report (e.g. an editor's import log) say
// "Container" instead of a bare "310".
func ObjectTypeName(code string) string {
	if known, ok := render.ShapeName[code]; ok {
		return known
	}
	return unrecognizedShapeName[code]
}

// missingElementAnchor makes a best-effort attempt at a diagram-space
// position for a top-level node Extract couldn't otherwise parse, so
// addMissingLabel's own diagnostic Label lands close to where the real
// element would have been instead of not appearing at all. Tries, in
// order: a rotate() transform's own center (the same true anchor most
// real two-port shapes use), then a descendant <path>'s own first drawn
// point, then a descendant <circle>'s own cx/cy, then a <rect>'s own
// center (n itself included for both — a bare untyped shape, unlike every
// real equipment symbol, generally isn't wrapped in its own outer <g> at
// all, the same reason parseRectangle/parseCircle read n's own attributes
// directly rather than a descendant's). false when none of these apply
// (a genuinely empty/unparseable node, or one recognized well enough for
// its own dedicated parser but shaped nothing like a rect/circle/path) —
// addMissingLabel skips adding a Label in that case, though
// Report.Skipped/Failed still record it either way.
func missingElementAnchor(n *svgtree.RawNode) (model.Point, bool) {
	if _, center, ok := parseRotate(n.FirstAttrDescendant("transform")); ok {
		return center, true
	}
	for _, p := range elementPaths(n) {
		subpaths, err := model.ParseSubpaths(p.Attr("d"))
		if err != nil {
			continue
		}
		for _, sp := range subpaths {
			if len(sp) > 0 {
				return sp[0], true
			}
		}
	}
	circles := n.Descendants("circle")
	if n.Tag == "circle" {
		circles = append([]*svgtree.RawNode{n}, circles...)
	}
	for _, c := range circles {
		cx, errX := strconv.ParseFloat(c.Attr("cx"), 64)
		cy, errY := strconv.ParseFloat(c.Attr("cy"), 64)
		if errX == nil && errY == nil {
			return model.Point{X: cx, Y: cy}, true
		}
	}
	rects := n.Descendants("rect")
	if n.Tag == "rect" {
		rects = append([]*svgtree.RawNode{n}, rects...)
	}
	for _, r := range rects {
		x, errX := strconv.ParseFloat(r.Attr("x"), 64)
		y, errY := strconv.ParseFloat(r.Attr("y"), 64)
		w, errW := strconv.ParseFloat(r.Attr("width"), 64)
		h, errH := strconv.ParseFloat(r.Attr("height"), 64)
		if errX == nil && errY == nil && errW == nil && errH == nil {
			return model.Point{X: x + w/2, Y: y + h/2}, true
		}
	}
	return model.Point{}, false
}

// addMissingLabel appends a red diagnostic Label at n's own best-effort
// position, naming the xsde2svg ObjectType code (dt) that couldn't be
// turned into a real Element/Connector — either because Extract doesn't
// recognize dt at all (a Report.Skipped call site) or because a
// recognized dt's own specific instance failed to parse (a Report.Failed
// one) — so nothing from the source SVG goes silently missing from the
// extracted diagram: a diagram author sees exactly where and what wasn't
// carried over, rather than a topology with an unexplained gap. Its own
// ID is left unset (0), the same as any other extracted Label lacking a
// real source id — see ensureLastId's own doc comment (frontend
// diagramOps.ts) for how that gets backfilled into a real unique one.
func addMissingLabel(d *model.Diagram, n *svgtree.RawNode, dt string) {
	anchor, ok := missingElementAnchor(n)
	if !ok {
		return
	}
	name := dt
	if known := ObjectTypeName(dt); known != "" {
		name = fmt.Sprintf("%s (%s)", known, dt)
	}
	d.Labels = append(d.Labels, model.Label{
		Layer:  resolveLayer(n.Attr("data-layer")),
		X:      anchor.X,
		Y:      anchor.Y,
		Size:   13,
		Text:   fmt.Sprintf("Missing: %s #%s", name, n.Attr("id")),
		Color:  "red",
		Anchor: "middle",
	})
}

// maxNumericID walks n's entire subtree (n included) and returns the
// largest integer "id" attribute found anywhere, or 0 if none parse — the
// same id space every real Element/Connector/Label/DigitalDevice's own
// source id already lives in (see Diagram.LastID's own doc comment).
// Extract uses this to seed a counter for the rare element it must
// synthesize an id for itself (one with no id in the original at all —
// see parseDigitalDeviceBackgroundRect), so a freshly assigned id can
// never collide with any real one already present in the document.
func maxNumericID(n *svgtree.RawNode) int {
	max := 0
	if id, err := strconv.Atoi(n.Attr("id")); err == nil && id > max {
		max = id
	}
	for _, c := range n.Children {
		if m := maxNumericID(c); m > max {
			max = m
		}
	}
	return max
}

// Extract parses raw as an xsde2svg-generated SVG and builds a Diagram.
func Extract(raw []byte, source string, voltageHints map[string]string) (*model.Diagram, Report, error) {
	root, err := svgtree.ParseRawTree(raw)
	if err != nil {
		return nil, Report{}, fmt.Errorf("slddoc: parsing SVG: %w", err)
	}
	if root == nil || root.Tag != "svg" {
		return nil, Report{}, fmt.Errorf("slddoc: not an SVG document")
	}

	width, _ := strconv.ParseFloat(root.Attr("width"), 64)
	height, _ := strconv.ParseFloat(root.Attr("height"), 64)
	nextSynthID := maxNumericID(root) + 1

	d := &model.Diagram{Width: width, Height: height, Source: source}
	// xsde2svg writes the canvas color as the root's own style
	// "background-color"; carry it into Editor.Background (the one editor
	// setting Render honors) so the diagram keeps it. Editor stays nil when
	// absent, leaving every setting to the reader's own defaults.
	if bg := model.StyleProp(root.Attr("style"), "background-color"); bg != "" {
		d.Editor = &model.EditorSettings{Background: bg}
	}
	report := Report{Skipped: map[string]int{}}

	// colors accumulates every raw data-voltage color seen (elements and
	// connectors both) just to compute the distinct set buildVoltageClasses
	// turns into d.VoltageClasses. elementVoltage/connectorVoltage instead
	// keep each element's/connector's own raw color index-aligned with
	// d.Elements/d.Connectors, for the per-instance resolution pass below —
	// needed because Element.Voltage/Connector.Voltage is an int (a
	// resolved VoltageClass id), not something a raw color string can be
	// stashed in along the way the way it could when Voltage was a string.
	var colors []string
	var elementVoltage []string
	var connectorVoltage []string
	var bindings []portBinding
	var labelNodes []*svgtree.RawNode
	// windingColors keys a PowerTransformer's own index in d.Elements to
	// its own per-winding raw colors (parsePowerTransformer's own extra
	// return value), index-aligned with that same element's own Windings —
	// resolved into each TransformerWinding.Voltage in the same pass that
	// resolves elementVoltage/connectorVoltage below, once colorToID
	// exists. A PowerTransformer has no single representative color of its
	// own (addElement is still called with "" for it, same as before), so
	// this needs its own side-channel rather than reusing elementVoltage.
	windingColors := map[int][]string{}
	// sectorColors is the same side channel for a Substation's (360) own
	// sector fills, resolved into each SubstationSector.Voltage.
	sectorColors := map[int][]string{}
	// lineHalos are the untyped polylines since the last typed node (see parseLine).
	var lineHalos []*svgtree.RawNode

	// cur is the source node being parsed, so addElement can read a lead
	// shape's own body size and lead length from it (inferLeads).
	var cur *svgtree.RawNode
	addElement := func(el model.Element, ports []model.Point, voltage string) {
		inferLeads(&el, cur, ports)
		applySourceAttrs(&el, cur)
		el.Group = parseGroup(cur)
		colors = append(colors, voltage)
		elementVoltage = append(elementVoltage, voltage)
		idx := len(d.Elements)
		d.Elements = append(d.Elements, el)
		for i, p := range ports {
			bindings = append(bindings, portBinding{idx, i, p})
		}
	}

	consumed := map[int]bool{}
	for i, n := range root.Children {
		cur = n
		if consumed[i] {
			continue
		}
		if n.Tag == "title" {
			d.Title = strings.TrimSpace(n.Text)
			continue
		}
		if n.Tag == "metadata" {
			layers, err := parseLayers(n.Text)
			if err != nil {
				return nil, Report{}, err
			}
			d.Layers = layers
			continue
		}

		dt := n.Attr("data-type")
		if dt == "" {
			// A bare top-level <text> is a free caption (Render's own
			// WriteLabel, and xsde2svg's plain text); every other untyped
			// node is <defs>, a style helper, or similar.
			if n.Tag == "text" {
				labelNodes = append(labelNodes, n)
			}
			// A Line's composite-style halos are untyped polylines just before it: xsde2svg's carry the line's id,
			// Render's a data-halo style name.
			if n.Tag == "polyline" {
				lineHalos = append(lineHalos, n)
			}
			// A bare top-level <image> is real xsde2svg's Backdrop/Image
			// file (shapes 11 and 12, element_11_12.go), written with no
			// id or data-type: each tag is one whole instance.
			if n.Tag == "image" {
				if el, err := parsePicture(n); err == nil {
					el.ID = nextSynthID
					nextSynthID++
					addElement(el, nil, "")
				} else {
					report.Failed = append(report.Failed, "image")
				}
			}
			continue
		}
		halos := lineHalos
		lineHalos = nil
		if dt == "5" {
			labelNodes = append(labelNodes, n)
			continue
		}
		if dt == "391" {
			// RTF text: xsde2svg already strips the formatting and draws the
			// plain lines as one <text> with a <tspan> per further line, the
			// same markup a Text label (5) has, so it becomes one. It has no
			// id and no data-name: a fresh id, attached to nothing.
			if t := firstTextChild(n); t != nil {
				lbl := textToLabel(t)
				if lbl.Text != "" {
					lbl.ID = nextSynthID
					nextSynthID++
					lbl.Layer = resolveLayer(n.Attr("data-layer"))
					lbl.Group = parseGroup(n)
					d.Labels = append(d.Labels, lbl)
				}
			}
			continue
		}
		if dt == model.BarInstrumentShape {
			if b, ok := parseBarInstrument(n); ok {
				d.BarInstruments = append(d.BarInstruments, b)
			} else {
				report.Failed = append(report.Failed, n.Attr("id"))
			}
			continue
		}
		if dt == "134" {
			if dd, ok := parseDigitalDevice(n); ok {
				d.DigitalDevices = append(d.DigitalDevices, dd)
				if i > 0 {
					if rect, ok := parseDigitalDeviceBackgroundRect(root.Children[i-1]); ok {
						// The real source never gives this rect its own id
						// (see parseDigitalDeviceBackgroundRect's own doc
						// comment) — synthesize one now rather than leaving
						// it at 0, which every other Element's id treats as
						// "unset" and which every synthesized rect would
						// otherwise share, colliding with each other.
						rect.ID = nextSynthID
						nextSynthID++
						addElement(rect, nil, "")
					}
				}
			} else {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
			}
			continue
		}
		if !elementDataTypes[dt] {
			report.Skipped[dt]++
			addMissingLabel(d, n, dt)
			continue
		}

		switch dt {
		case "24":
			el, voltage, err := parseBusBar(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, voltage)

		case "3":
			el, err := parseRectangle(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "11":
			el, err := parsePicture(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			if el.ID == 0 {
				el.ID = nextSynthID
				nextSynthID++
			}
			addElement(el, nil, "")

		case "319":
			el, err := parseSmallWindow(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			if el.ID == 0 {
				// An older export's Small window has no id.
				el.ID = nextSynthID
				nextSynthID++
			}
			addElement(el, nil, "")

		case "4":
			el, err := parseCircle(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "2":
			el, err := parseArrow(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "113":
			el, err := parseButton(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "310":
			// An older export's outline is the bare <path> straight after
			// the caption group (element_310.go's own write order).
			var next *svgtree.RawNode
			if i+1 < len(root.Children) {
				next = root.Children[i+1]
			}
			el, err := parseContainer(n, next)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "103", "102":
			el, err := parseStatusTile(n, dt)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "302":
			el, err := parseWindowIcon(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "335":
			el, err := parseRoad(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "292":
			el, err := parsePole(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "1":
			el, err := parseLine(n, halos)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "26":
			// Same id situation as an Arc just below (element_26.go
			// passes no rtId either).
			id, idErr := parseElementID(n)
			el, ports, voltage, err := parseFork(n, id)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			if idErr != nil || id == 0 {
				el.ID = nextSynthID
				nextSynthID++
			}
			addElement(el, ports, voltage)

		case "9":
			// The real source never gives an arc an id (element_9.go
			// passes no rtId), so synthesize one, same as a DigitalDevice's
			// own background rect above; keep a real one if present.
			id, idErr := parseElementID(n)
			el, err := parseArc(n, id)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			if idErr != nil || id == 0 {
				el.ID = nextSynthID
				nextSynthID++
			}
			addElement(el, nil, "")

		case "16":
			el, err := parsePolygon(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "21", "22", "23", "28":
			c, voltage, err := parseConnector(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			colors = append(colors, voltage)
			connectorVoltage = append(connectorVoltage, voltage)
			c.Group = parseGroup(n)
			d.Connectors = append(d.Connectors, c)

		case "7":
			el, voltage, err := parseJunctionPoint(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, []model.Point{{X: el.X, Y: el.Y}}, voltage)
			// A fixed xsde2svg version wraps a junction point's own
			// optional ParamText/SubscriptName <text> in the same <g> as
			// its circle (see parseJunctionPoint's own doc comment) — read
			// separately here since it needs el.ID, already resolved above.
			if lbl, ok := parseAttachedLabel(n, el.ID); ok {
				d.Labels = append(d.Labels, lbl)
			}

		case "106":
			el, err := parseLamp(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")
			// A fixed xsde2svg version wraps a Lamp's own optional
			// ParamText/SubscriptName <text> in the same <g> as its
			// circle (see parseLamp's own doc comment) — read separately
			// here since it needs el.ID, already resolved above.
			if lbl, ok := parseAttachedLabel(n, el.ID); ok {
				d.Labels = append(d.Labels, lbl)
			}

		case "320003":
			el, err := parseFaultPassageIndicator(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "83":
			el, ports, err := parseConnectorArrow(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, "")

		case "10":
			el, ports, err := parseConnectorPoint(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, "")

		case "60":
			el, ports, voltage, err := parseZoneDivision(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "130":
			el, voltage, err := parseDevice(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			if n.Tag == "path" && i+1 < len(root.Children) && isDeviceText(root.Children[i+1]) {
				consumed[i+1] = true
			}
			addElement(el, nil, voltage)

		case "320007":
			el, voltage, err := parseLED(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, voltage)

		case "320002":
			el, err := parseLampOnPole(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "320001":
			el, err := parsePowerflowIndicator(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "312":
			el, err := parseTable(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "313":
			el, err := parseTable2(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, nil, "")

		case "41", "42", "43", "71", "162", "320006", "49", "33", "34", "35", "203", "388", "37", "29", "76", "154", "14", "51", "56", "32", "146", "156", "330004", "330005":
			el, ports, voltage, err := parseTwoPortDevice(n, twoPortShapes[dt], dt)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			if dt == "330004" {
				el.PropertyText = substationPropertyText(n)
				if el.Orient == 90 || el.Orient == -90 {
					el.Terminal = model.TerminalLeft
				}
				el.Orient, el.Mirror = 0, false
			}
			addElement(el, ports, voltage)

		case "50":
			el, ports, voltage, err := parseWithdrawableSectionalizer(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "399":
			el, ports, voltage, err := parsePowerCircuitBreaker(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "397":
			el, ports, voltage, err := parseOnePortDevice(n, model.ClassReactorShunt, "397")
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "168":
			el, ports, voltage, err := parseOnePortDevice(n, model.ClassSurgeArrester, "168")
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "172":
			el, ports, voltage, err := parseOnePortDevice(n, model.ClassCapacitorBank, "172")
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "52":
			el, ports, voltage, err := parseHalfChassis(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "166":
			el, ports, voltage, err := parseDisconnectorFuse(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "163":
			el, ports, voltage, err := parseShortCircuiterNoGround(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "157":
			el, ports, voltage, err := parseThyristor(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "6":
			el, ports, voltage, err := parseBooster(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "55":
			el, ports, voltage, err := parseVoltageTransformer(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "44":
			el, ports, voltage, err := parseKnifeSwitch(n, model.ClassKnifeSwitch, "44")
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "175":
			el, ports, voltage, err := parseKnifeSwitch(n, model.ClassKnifeSwitch3, "175")
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "174":
			el, ports, voltage, err := parseOnePortDevice(n, model.ClassSynchronousCompensator, "174")
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "330001", "330002", "330003":
			class := map[string]model.Class{"330001": model.ClassLoad, "330002": model.ClassNetworkInfeed, "330003": model.ClassStaticVarCompensator}[dt]
			el, ports, voltage, err := parseOnePortDevice(n, class, dt)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			if dt == "330003" {
				if text := substationPropertyText(n); text != "SVC" {
					el.PropertyText = text
				}
				if svcBodyAbove(n) {
					el.Terminal = model.TerminalBottom
				}
			}
			addElement(el, ports, voltage)

		case "39":
			el, ports, voltage, err := parseOnePortDevice(n, model.ClassSynchronousMotor, "39")
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "173":
			el, ports, voltage, err := parseOnePortDevice(n, model.ClassGenerator, "173")
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "31":
			el, ports, voltage, err := parseGround(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "54":
			el, ports, voltage, err := parseGroundSwitch(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "398":
			el, ports, voltage, err := parseShortCircuiter(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "385":
			el, ports, voltage, err := parsePackageSubstation(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "386":
			el, ports, voltage, err := parseEnclosedSubstation(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "164":
			el, ports, voltage, err := parseSectionalizer(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "19":
			el, ports, voltage, err := parseAnchorPole(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "38":
			el, ports, voltage, err := parsePowerPlant(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "389":
			el, ports, voltage, err := parseBlockingFilter(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			addElement(el, ports, voltage)

		case "360":
			el, ports, voltage, sColors, err := parseSubstation(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			sectorColors[len(d.Elements)] = sColors
			addElement(el, ports, voltage)
			colors = append(colors, sColors...)

		case "47":
			el, ports, wColors, err := parsePowerTransformer(n)
			if err != nil {
				report.Failed = append(report.Failed, n.Attr("id"))
				addMissingLabel(d, n, dt)
				continue
			}
			if i+2 < len(root.Children) && looseRegulationArrow(root.Children[i+1], root.Children[i+2], n) {
				consumed[i+1], consumed[i+2] = true, true
				if !slices.ContainsFunc(el.Windings, func(w model.TransformerWinding) bool { return w.TapChanger }) && len(el.Windings) > 0 {
					el.Windings[0].TapChanger = true
				}
			}
			idx := len(d.Elements)
			addElement(el, ports, "")
			windingColors[idx] = wColors
			colors = append(colors, wColors...)
		}
	}

	if d.Layers == nil {
		d.Layers, _ = parseLayers("")
	}
	addMissingLayers(d)

	classes, colorToID := model.BuildVoltageClasses(colors, voltageHints)
	d.VoltageClasses = classes
	for i := range d.Elements {
		d.Elements[i].Voltage = colorToID[model.NormalizeColor(elementVoltage[i])]
	}
	for i := range d.Connectors {
		d.Connectors[i].Voltage = colorToID[model.NormalizeColor(connectorVoltage[i])]
	}
	for idx, sColors := range sectorColors {
		for i, c := range sColors {
			if i < len(d.Elements[idx].Sectors) {
				d.Elements[idx].Sectors[i].Voltage = colorToID[model.NormalizeColor(c)]
			}
		}
	}
	for idx, wColors := range windingColors {
		for i, c := range wColors {
			if i < len(d.Elements[idx].Windings) {
				d.Elements[idx].Windings[i].Voltage = colorToID[model.NormalizeColor(c)]
			}
		}
	}

	nextSynthID = tapWiresThroughJunctions(d, bindings, nextSynthID)
	nextSynthID = tapPortsOntoWires(d, bindings, nextSynthID)
	nextSynthID = tapWireEndsOntoWires(d, bindings, nextSynthID)
	buildTopology(d, bindings)
	// append, not assign — d.Labels may already hold addMissingLabel's own
	// diagnostic entries from earlier in this same loop, which matchLabels
	// itself knows nothing about and would otherwise silently clobber.
	d.Labels = append(d.Labels, matchLabels(d, labelNodes)...)

	duplicateIDs := model.DuplicateIDs(d)
	nextSynthID = model.AssignUniqueIDs(d, nextSynthID)
	model.FillNewIDs(d, duplicateIDs)
	report.DuplicateIDs = duplicateIDs
	if nextSynthID-1 > d.LastID {
		d.LastID = nextSynthID - 1
	}

	report.Elements = len(d.Elements)
	report.Connectors = len(d.Connectors)
	report.Labels = len(d.Labels)
	report.DigitalDevices = len(d.DigitalDevices)
	report.BarInstruments = len(d.BarInstruments)
	report.Nodes = len(d.Nodes)
	return d, report, nil
}
