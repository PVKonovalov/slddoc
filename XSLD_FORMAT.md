# slddoc XSLD format

This document describes the XSLD format of a single-line diagram (SLD) as read by
`slddoc.Load` and written by `(*Diagram).Save`. The authoritative definition is
the `xml` struct tags in [`model.go`](model.go); this document explains them.

## 1. Overview

A `.xsld` diagram file is the **source of truth** for one SLD. It records:

- what equipment is on the diagram, where, and how it is drawn;
- the **electrical topology** — which terminals are connected to which;
- voltage classes, visibility layers, text labels and readouts.

The SVG is always *derived* from it (`slddoc.Render`), never the other way
round — except for `slddoc.Extract`, which reconstructs a diagram from an
existing xsde2svg-generated SVG as a one-time import.

| Producer / consumer | Role |
|---|---|
| `slddoc.Extract` (sld-svg `svg-sld extract`, sld-editor `.svg` import) | writes diagrams reconstructed from xsde2svg SVGs |
| sld-editor | reads and writes diagrams interactively |
| `slddoc.Render` (sld-svg `svg-sld render`, sld-editor) | reads a diagram, produces an xsde2svg-compatible SVG |

Diagrams produced by `Extract` leave every editor-only field (e.g. `<editor>`,
label `id`s on old files) at its zero value; readers must treat every optional
field as possibly absent.

### General conventions

- Encoding is UTF-8 with a standard `<?xml version="1.0" encoding="UTF-8"?>` header.
- **Coordinates** are floating-point numbers in diagram units (the same units as
  the SVG's user space). X grows to the right, Y grows **down**.
- **Booleans** are written as `true`; `false` is written by omitting the attribute.
- **Optional attributes** are omitted when they hold their zero value (`0`, `""`,
  `false`). An absent attribute and its zero value mean the same thing.
- **Colors** are free-text CSS/SVG colors: a name (`red`, `lawngreen`), `#rrggbb`,
  or `none`.
- Empty collections are omitted entirely (no empty `<labels/>` wrapper).
- Unknown elements and attributes are ignored by `Load`.

## 2. Ids

Every `Layer`, `VoltageClass`, `Node`, `Element`, `Connector`, `Label`,
`DigitalDevice`, `BarInstrument` and `Function` carries an `id`:

- an id is a **plain positive integer**, never a string;
- there is **one shared id space** for elements, connectors, labels, digital
  devices and bar instruments — no two of them share an id (the SVG uses the same bare integer as
  its DOM `id`);
- `0` means **"unset"** in every field that *references* an id (`voltage`, `for`,
  `defaultVoltage`, ...), since a real id is never 0. The one exception is
  layer `0`, which is the real, always-present base layer (see §4.1).

`<diagram lastId="…">` is the high-water mark of the editor's autoincrement
counter: the next new object gets `lastId + 1`. A diagram without `lastId` gets
one computed (the highest existing id) when the editor opens it.

The element `shape` attribute is **not** an id — it is a symbol-library key
(an xsde2svg ObjectType code such as `"41"`) and stays a string.

## 3. Document structure

```xml
<?xml version="1.0" encoding="UTF-8"?>
<diagram width="1800" height="1200" source="diagram.svg" lastId="42">
  <editor gridSpacing="10" snap="true" showGrid="true" background="#12161d"
          defaultVoltage="1" showNodes="true"/>
  <tracingImage file="diagram.tracing.png" x="0" y="0" width="1800" height="1200" opacity="0.4"/>
  <scheme source="rsdu" ref="4512"/>
  <object source="rsdu" kind="equipment" ref="1001:7"/>
  <layers>          <layer .../>          ... </layers>
  <voltageClasses>  <class .../>          ... </voltageClasses>
  <stateColors>     <state .../>          ... </stateColors>
  <nodes>           <node .../>           ... </nodes>
  <elements>        <element ...>...      ... </elements>
  <connectors>      <connector ...>...    ... </connectors>
  <labels>          <label ...>text       ... </labels>
  <digitalDevices>  <digitalDevice .../>  ... </digitalDevices>
  <barInstruments>  <barInstrument ...>   ... </barInstruments>
  <functions>       <function .../>       ... </functions>
  <history>         <revision .../>       ... </history>
</diagram>
```

Child sections always appear in this order when written; each one is optional.

### 3.1 `<diagram>`

| Attribute | Type | Req. | Meaning |
|---|---|---|---|
| `width` | number | yes | Canvas width in diagram units |
| `height` | number | yes | Canvas height in diagram units |
| `source` | string | no | File the diagram was extracted from (e.g. `diagram.svg`); informational |
| `title` | string | no | Page title; a saved SVG carries it as its top-level `<title>`, and extraction reads it from there |
| `lastId` | int | no | Id high-water mark (see §2) |
| `frequency` | number | no | Power system frequency, Hz |

The diagram may also hold one `<sourceParams>` (§4.12).

### 3.2 `<editor>` (optional)

The editor's per-diagram preferences. Only `background` affects rendering (the
SVG background color); everything else is editor UI state. Absent for diagrams
never saved by sld-editor — readers fall back to their own defaults. `svg-sld
extract` writes an `<editor>` carrying only `background`, taken from the source
SVG root's `background-color` style, when that style is present.

| Attribute | Type | Meaning |
|---|---|---|
| `gridSpacing` | number | Grid step in diagram units |
| `snap` | bool | Snap placement/drag to the grid |
| `showGrid` | bool | Draw the grid overlay |
| `background` | color | Canvas background color |
| `defaultVoltage` | id → `class` | Voltage class newly placed objects start with (0 = none) |
| `activeLayer` | id → `layer` | Layer newly placed objects go on (0 = the base layer) |
| `showNodes` | bool | Draw a debug marker at every `<node>` |
| `jumpSameVoltage` | bool | Also put a wire jump where two buswork wires of the same voltage class cross; absent = the editor's default |
| `designationFormat` | string | What designation labels show: `full` (`=E1=T1-QA1`, the default) or `short` (`QA1`: the product part without its dash; elements are then numbered per letter code across the diagram, so it stays unique); see §4.11 |
| `designationLayer` | id → `layer` | The layer designation labels go on (0 = not created yet) |

### 3.3 `<tracingImage>` (optional)

A picture sld-editor shows under the diagram to draw it over. Editor state only: never rendered, exported or read by
`Extract`.

| Attribute | Type | Meaning |
|---|---|---|
| `file` | string | Image file name, in the same folder as the diagram's `.xsld` (sld-editor writes `<diagram>.tracing.<ext>`) |
| `x`, `y`, `width`, `height` | number | Its place in diagram units |
| `opacity` | number | 0…1 |
| `hidden` | bool | Not shown |

## 4. Sections

### 4.1 `<layers>` / `<layer>`

Visibility layers — a viewer can toggle everything on one layer at once.

| Attribute | Type | Req. | Meaning |
|---|---|---|---|
| `id` | int | yes | Layer id. `0` is the base layer |
| `name` | string | yes | Display name |
| `z` | int | no | Drawing order (default 0). Render draws all items of the lowest `z` first, so a higher layer covers a lower one; layers with the same `z` are drawn together, in the usual order (devices, wires, indicators, labels, digital devices) |

Every element, connector, label and digital device carries exactly one `layer`
reference (default `0`).

In the rendered SVG (as in xsde2svg output) every item off the base layer
carries `data-layer="<id>"` on its root node, and a `<metadata>` block right
after `<svg>` lists the non-base layers:
`{"layers":[{"id":"20","label":"Disconnectors","z":2}],"base":{"label":"Base","z":1}}`.
`z` and `base` (the base layer's name and `z`, written only when not the
defaults) are this package's additions, ignored by viewers. `Extract` reads
them back, and gives any layer id an item uses without a `<metadata>` entry a
layer named "Layer N".

Items may also share a `group` (an id from the shared id space; absent or `0` =
not grouped). A group is an editor selection aid only: it changes neither
drawing order nor topology, its members may sit on different layers, and
groups do not nest. In the rendered SVG each member carries
`data-group="<id>"` on its root node, after `data-layer`, with no wrapping
`<g>`; `Extract` reads it back and gives each group a fresh id.

### 4.2 `<voltageClasses>` / `<class>`

A logical voltage level and the color it is drawn with. Voltage is a property of
an element/connector; **color is recorded only here**.

| Attribute | Type | Req. | Meaning |
|---|---|---|---|
| `id` | int | yes | Class id |
| `name` | string | yes | Display name, e.g. `10 kV`. Extract uses the color itself as the name when it has no voltage hint for it |
| `color` | color | yes | Drawing color |

### 4.2.1 `<stateColors>` / `<state>`

The color a switching device is filled with in each state (its `{fill}` and the
saved SVG's `data-fill`). Optional: a state not listed here is drawn from the
renderer's own legend (the editor's `state_colors` setting), which the editor
also copies in when it saves a diagram that has none.

| Attribute | Type | Req. | Meaning |
|---|---|---|---|
| `state` | int | yes | Element `state` value: 0 open, 1 closed, 2 intermediate, 3 faulty |
| `color` | color | yes | Fill color |

### 4.3 `<nodes>` / `<node>`

An **electrical junction**. Every element port and connector end that references
the same node id is electrically connected — this is the whole topology model.

| Attribute | Type | Req. | Meaning |
|---|---|---|---|
| `id` | int | yes | Node id |
| `x`, `y` | number | yes | Position of the junction (informational: used for display/editing, not for connectivity) |
| `mrid` | string | no | The CIM ConnectivityNode it was imported from (see §4.9) |

### 4.4 `<elements>` / `<element>`

One placed object: electrical equipment (breaker, transformer, busbar, ...) or a
decorative shape (rectangle, line, table, ...).

**Common attributes**

| Attribute | Type | Req. | Meaning |
|---|---|---|---|
| `id` | int | yes | Element id |
| `class` | string | yes | Equipment kind (see §7.1), independent of how it is drawn |
| `shape` | string | yes | Symbol-library key / xsde2svg ObjectType code (see §7.1) |
| `name` | string | no | Dispatch name, e.g. `В-10 Л-11`. Rendered as `data-name` |
| `voltage` | id → `class` | no | Voltage class (0 = unassigned) |
| `layer` | id → `layer` | yes | Layer (default 0) |
| `group` | id | no | Group (0 = none, see §4.1). Rendered as `data-group` |
| `x`, `y` | number | yes | Anchor: the symbol's rotation center (for points-based shapes, informational — the midpoint of its geometry) |
| `orient` | int | no | Rotation around the anchor, in degrees, clockwise (SVG `rotate`). Multiples of 90; negative values and ±270 occur in extracted files |
| `mirror` | bool | no | Flip the symbol horizontally in its local frame, before rotation. Editor-only; Extract never sets it |
| `scale` | int | no | xsde2svg size step: the symbol template is drawn √2^`scale` times its library size about the anchor, stroke width unchanged; a terminal (tx,ty) sits at (int(tx·√2^s), int(ty·√2^s)). Only for template-drawn classes and a power transformer (`UsesSizeStep`); 0 = library size. Extract reads it from xsde2svg's `data-scale` (since 1.4.28), else sets it for lead shapes (from the drawn body) and a power transformer (from its circle radius, Scale(s, 22)); the range is −2…5; for the rest the editor infers it on SVG import from where the ports sit |
| `span` | number | no | Lead shapes only (breakers 41, load-break switch 42, disconnectors 71/162, 163, 164, 166, fuse 203, 399 — `HasLeads`): distance between the two terminals in diagram units. The leads are drawn out to ±`span`/2 along the local y axis; the body keeps its size step. 0 = the library's spacing at that step. Extract reads it from the two port points |
| `cim` | string | no | The CIM class the element exports as, when its class allows more than one (see §7.1); absent = the default |
| `mrid` | string | no | The item's identity: the `IdentifiedObject.mRID` of the CIM equipment it was imported from, else a UUID v7 the editor assigned (see §4.9) |
| `function` | id → `function` | no | The connection it belongs to (0 = none, see §4.11) |
| `pinned` | bool | no | `true`: the `function` assignment was made by hand (the editor's hierarchy tree or Properties). Designate and BuildHierarchy never move the element to another connection; without a `function` it means "in no connection" (see §4.11); absent = decided by topology |

**Children**

```xml
<element ...>
  <port name="1" node="7"/>          <!-- zero or more -->
  <geometry><point x=".." y=".."/>...</geometry>   <!-- points-based shapes only -->
  <windings>...</windings>           <!-- PowerTransformer only -->
  <electrical .../>                  <!-- nameplate parameters, see §6.6 -->
  <rows>/<columns>/<cells>           <!-- Table2 only -->
</element>
```

**`<port>`** — one electrical terminal.

| Attribute | Type | Meaning |
|---|---|---|
| `name` | string | Terminal name: `"1"`, `"2"`, ... in order |
| `node` | id → `node` | The node this terminal is connected to |
| `mrid` | string | The CIM Terminal it was imported from (a busbar: its first port only; see §4.9) |

Decorative shapes (Rectangle, Arrow, Circle, Line, Polygon, Arc, Road, Button, WindowIcon, PostPole,
Table, Table2, PowerflowIndicator) never have ports. See §5 for how ports
form the topology and §6 for per-class attributes.

### 4.5 `<connectors>` / `<connector>`

A drawn wire: a polyline whose two ends are nodes.

| Attribute | Type | Req. | Meaning |
|---|---|---|---|
| `id` | int | yes | Connector id |
| `kind` | string | yes | Wire kind (see §7.2) |
| `name` | string | no | Line name, e.g. `Line2`. Rendered as `data-name` for `OverheadLine`/`CableLine` only |
| `voltage` | id → `class` | no | Voltage class |
| `layer` | id → `layer` | yes | Layer |
| `group` | id | no | Group (0 = none, see §4.1). Rendered as `data-group` |
| `dashed` | bool | no | Draw dashed |
| `lineStyle` | enum | no | `CableLine` only: `solid`, `dashed` (default), `dashDot`, `dotted` |
| `cim` | string | no | `LinkToObject` only: the CIM class it exports as, `EnergyConsumer` (default, absent) or `EnergySource` |
| `mrid`, `fromMrid`, `toMrid` | string | no | `BusWork`/`OverheadLine`/`CableLine`/`LinkToObject`: `mrid` is the item's identity (see element); `fromMrid`/`toMrid` are the CIM Terminals it was imported from, at `from` and `to` (see §4.9) |
| `from` | id → `node` | yes | Node at the first point |
| `to` | id → `node` | yes | Node at the last point |

Children: two or more `<point x=".." y=".."/>`, **directly** inside
`<connector>` (no `<geometry>` wrapper), in drawing order, then an optional
`<electrical .../>` (`OverheadLine`/`CableLine` only, see §6.6). The first point
coincides with node `from`, the last with node `to`. Editor-drawn wires are
orthogonal (horizontal/vertical segments only), but that is not a format rule.

### 4.6 `<labels>` / `<label>`

A standalone text caption. The text is the element's character content; a
newline (`&#xA;` or a literal line break) starts a new line.

| Attribute | Type | Req. | Meaning |
|---|---|---|---|
| `id` | int | yes | Label id. Older files may have `0` on every label; the editor assigns fresh ids on open |
| `for` | id → `element` | no | Element this label annotates. Informational only — it is not a live link and the label does not follow the element |
| `layer` | id → `layer` | yes | Layer |
| `group` | id | no | Group (0 = none, see §4.1). Rendered as `data-group` |
| `x`, `y` | number | yes | Text anchor point |
| `size` | number | yes | Font size in diagram units |
| `anchor` | enum | no | Horizontal anchor: `start` (default), `middle`, `end` |
| `valign` | enum | no | Vertical anchor: `top`, `middle`; absent = text baseline at `y` |
| `bold` | bool | no | Bold text |
| `underline` | bool | no | Underlined text (`text-decoration: underline`, Modus fontStyle `UNDERLINE`) |
| `italic` | bool | no | Italic text (`font-style:italic`, Modus fontStyle `ITALIC`) |
| `color` | color | no | Text color (default `white`) |
| `font` | string | no | Font family (default `Arial`) |
| `rotate` | number | no | Clockwise turn in degrees about `x`,`y`, in (-180, 180]; absent = level. Rendered as `transform="rotate(a,x,y)"`, read back from xsde2svg's `rotate(a,cx,cy)` (Modus `angle`/`orient`), and exported to CIM as `TextDiagramObject` `rotation` |

```xml
<label id="2674" for="4500" layer="0" x="1110" y="223" size="13" anchor="start">1 сш 10 кВ</label>
```

### 4.7 `<digitalDevices>` / `<digitalDevice>`

A SCADA analog readout (xsde2svg shape 134, digital instrument). Has the same
text-style attributes as `<label>` (`id`, `layer`, `group`, `x`, `y`, `size`, `anchor`,
`valign`, `bold`, `color`, `font`), plus:

| Attribute | Type | Req. | Meaning |
|---|---|---|---|
| `name` | string | no | SCADA tag/point name (rendered as `data-name`, not displayed) |
| `value` | string | yes | Placeholder value shown in place of a live reading, e.g. `0.00` |
| `unit` | string | no | Unit suffix, e.g. `MW`, drawn right after the value |

### 4.7.1 `<barInstruments>` / `<barInstrument>`

A bar instrument (type code `320008`, this project's own item, no xsde2svg shape): a measured value drawn as a bar
along a track from `min` to `max`, coloured by the zone of the value. Optional; older files have none. Carries
`id`, `layer`, `group` and the binding attributes of §4.10 (`precision`, `features`, `componentType`,
`componentEdited`, `<bindings>`), plus:

| Attribute | Type | Req. | Meaning |
|---|---|---|---|
| `x`, `y` | number | yes | The track's min end, on its axis |
| `orient` | `h` \| `v` | no | `h` (absent): grows to the right; `v`: grows upward |
| `length`, `thickness` | number | no | Track length and bar thickness; absent: the renderer's default (`bar_instrument` config) |
| `name` | string | no | SCADA tag name (`data-name`) |
| `unit` | string | no | Unit shown after the value |
| `min`, `max` | number | yes | The range; `min < max` |
| `origin` | number | no | Where the bar starts, within the range; absent: `min` |
| `lowAlarm`, `lowWarning`, `highWarning`, `highAlarm` | number | no | Setpoints set in the editor, ordered `lowAlarm ≤ lowWarning ≤ highWarning ≤ highAlarm`, within the range; absent: not set |
| `deadband` | number ≥ 0 | no | Hysteresis of zone changes, applied by the viewer |
| `value` | number | yes | The current (default) value shown until live data arrives; may lie outside the range |
| `valueSize` | number | no | Font size of the value text, px; absent or 0: the renderer's default (12 unless configured); not negative |
| `showValue`, `showScale`, `showZones` | bool | no | Display options; absent: the renderer's default |

An optional child `<colors track normal warning alarm bad/>` overrides the renderer's default colours; an absent
attribute keeps the default. The setpoints may also be bound (§4.10, kinds `setpointLA`…`setpointHA`). `Load` keeps
an instrument whose values break the rules above; `ValidateBarInstruments` reports it.

Zones: `alarm` when the value is below `lowAlarm` or above `highAlarm`, else `warning` when below `lowWarning` or
above `highWarning`, else `normal`; an unset setpoint is skipped.

`Render` writes one `<g id data-type="320008" data-name data-orient data-len data-thickness data-min data-max
data-origin [data-la data-lw data-hw data-ha] [data-deadband] data-precision [data-unit] data-value data-colors
transform="translate(x,y)">` holding a `<g class="bar-axis">` (with `transform="rotate(-90)"` when vertical) with
`bar-track`, `bar-zones` (`bar-zone-la/lw/hw/ha`, when zones are shown), `bar-limits` (`bar-limit-la/lw/hw/ha`, all
four always, hidden when unset), `bar-origin` (when `origin` ≠ `min`), `bar-fill`, `bar-over-max`, `bar-over-min`
and `bar-scale` (when shown), then an upright `<text class="bar-value">` (when shown). This markup is the contract
with the SCADA viewer, which moves the bar end, recolours it and updates the text from live data. `Extract` reads it
back; its colours come back as `<colors>`.

```xml
<barInstrument id="31" layer="0" x="400" y="120" length="150" thickness="6" name="U" unit="kV" min="0" max="150"
    lowWarning="100" highWarning="121" highAlarm="126" value="123.4" precision="1">
  <bindings>
    <binding source="rsdu" kind="meas1" ref="2011:9" option="GLT_ANALOG_OPT_INSTANT"/>
  </bindings>
</barInstrument>
```

### 4.8 `<history>` / `<revision>`

The diagram's save history, oldest first. sld-editor's server appends one
`<revision>` on every save (it keeps the history already on disk, not one sent by
the client) and keeps only the most recent entries. Not rendered.

| Attribute | Type | Req. | Meaning |
|---|---|---|---|
| `time` | RFC 3339 timestamp | yes | When the save happened (UTC) |
| `ip` | string | no | Client IP address the save came from |
| `note` | string | no | Why, when it was not an ordinary save: `mrids`, the server assigned mRIDs (§4.9) when the diagram was opened |

A `<revision>` may hold `<mridChange>` children: the deliberate changes of an item's `mrid` made in that save (§4.9),
one per change, in the order made. They are the record a reader of the file (rdss-dms on re-import) uses to tell a
deliberate change of an item's identity from a new item.

| `<mridChange>` attribute | Type | Req. | Meaning |
|---|---|---|---|
| `item` | int | yes | The `id` of the element or connector whose `mrid` changed |
| `winding` | int | no | For a transformer winding: its 1-based end number (CIM `endNumber`), i.e. its position among the element's `<winding>`s when the change was made; `item` is then the element |
| `from` | string | no | The `mrid` before; absent when the item had none |
| `to` | string | yes | The `mrid` after |

```xml
<revision time="2026-10-15T10:42:07Z" ip="10.0.3.41"/>
<revision time="2026-12-11T09:00:00Z" ip="10.0.3.41">
  <mridChange item="12" from="0198a3c0-0000-7000-8000-000000000001" to="7c1d0b52-2f0a-4c7e-9a43-3b1f0e6d2a10"/>
</revision>
```

The editor keeps the most recent 200 revisions and never trims one that holds `<mridChange>` children, so those
records stay as long as the diagram does; plain revisions beyond the 200 are dropped, oldest first.

### 4.9 CIM identities — `mrid`

A CIM import (slddoc `ImportCIM`) writes the `IdentifiedObject.mRID` of what each item stands for, or the
object's `rdf:ID` without its leading `_` when it has none: on an element (its equipment), a port (its Terminal),
a winding (its PowerTransformerEnd), a line or link (its equipment, and `fromMrid`/`toMrid` its Terminals) and a
node (its ConnectivityNode; never a bus-branch model's TopologicalNode). A changeover knife switch, two
Disconnectors in one element, keeps none.

The CIM export writes each object it makes for such an item with that mRID and `rdf:ID="_<mrid>"`; one that is
already taken (a copy that kept it) or is not of letters, digits, `.`, `_` and `-` gets the usual derived one, and
the export notes it (`mrid`). A ConnectivityNode takes the mRID its Nodes keep when they keep exactly one between
them (Nodes added since keep none); joined ones keep several and get a derived one. Containers, base voltages and
everything else the export derives get derived mRIDs.

**An item's `mrid` is its primary key.** It is set once, when the item is created, and never changes for the life of
that item; a new `mrid` means a new item (a copy, a newly drawn item, the new piece of a split line), never the same
item again. The same equipment on two diagrams is recognised by the same `mrid`. Hence:

- The editor gives every item that is equipment its own `mrid`, a lower-case UUID version 7: an element with terminals
  or windings, each transformer `<winding>`, and a connector of kind `BusWork`, `OverheadLine`, `CableLine` or
  `LinkToObject`. Nodes, ports, labels, digital devices and bar instruments get none. The client assigns it when it
  creates the item (placed, drawn, pasted, duplicated, inserted as a custom element, split off a wire); a diagram
  opened or imported without them has them filled in (slddoc `EnsureMRIDs`) and returned to the client at once. A save
  never generates one: it only reports what is missing or duplicated.
- An `mrid` already present, a UUID or not, is never replaced. Of several items of a diagram holding the same one, the
  one with the lowest id keeps it (ids only grow, so it is the original) and the others get new ones
  (`DuplicateMRIDs` lists them, the original first).
- Copy and duplicate drop the source's `mrid`, so the copy gets a new one. Cut and paste is a move: a pasted item keeps
  its `mrid` when no item of the target diagram holds it (the cut removed the source), within one diagram and across
  diagrams.
- Changing an item's class or shape keeps its `mrid`.
- Splitting a line: the piece that keeps the id keeps `mrid` and `fromMrid` and loses `toMrid`; the new piece gets a
  new `mrid` and the old `toMrid`, and no `fromMrid`. Ports and Terminals get no mRID of their own from the editor.
- A whole diagram copied to a new one ("Save As"; `RenewMRIDs`) gets new ones throughout and loses the CIM identities
  of its nodes, ports and line Terminals. Renaming or moving the same diagram keeps them.
- The user may set an item's `mrid` on purpose (equipment owned by another party whose mRID its owner gave), and
  nothing else changes it. Each such change is written in the history as a `<mridChange>` child of the revision of
  the save that made it (§4.8), so a reader can tell a deliberate change from a new item and propose an alias or a join
  without guessing. A diagram copied to a new one drops the original's records, as its equipment is new.
  A transformer's windings reordered later (§6.4) get new end numbers, a record keeps the one of its time; the
  winding's own `mrid` is its identity.

### 4.10 SCADA bindings — `<bindings>`, `<scheme>`, `<object>`

Links of diagram items to objects of a SCADA data provider, e.g. RSDU. Not rendered; `Extract`, `Repair` and the CIM export/import ignore them.

An `<element>`, `<digitalDevice>`, `<barInstrument>`, `<label>` or `<connector>` may carry a `<bindings>` list and three attributes. A
`<label>` writes `<bindings>` after its text; reading drops the indentation before it, so a bound label's text can't
end in a line break followed by blanks:

| Attribute | Type | Meaning |
|---|---|---|
| `precision` | int | Decimal places of a shown value (0 = provider default) |
| `features` | string | Provider's display feature aliases, comma-separated (RSDU: `VS_COMP_FEATURE.DEFINE_ALIAS`) |
| `componentType` | string | Provider's component type the item is exported as, opaque outside it (RSDU: `VS_TCOMP.ID`); absent: chosen by shape |
| `componentEdited` | bool | `true`: `precision`, `features` or `componentType` changed since the last export (see `<deletedBindings>` below) |

`<binding>`:

| Attribute | Type | Req. | Meaning |
|---|---|---|---|
| `source` | string | yes | Provider, e.g. `rsdu` |
| `kind` | `equipment` \| `meas1` \| `meas2` \| `jump` \| `setpointLA` \| `setpointLW` \| `setpointHW` \| `setpointHA` | yes | What the binding supplies: the equipment, the main parameter, the additional parameter, a scheme/panel/report to open, or a bar instrument's low alarm, low warning, high warning or high alarm setpoint (only on a `<barInstrument>`) |
| `ref` | string | yes | Provider's key of the object, opaque outside it (RSDU: `tableId:id`, `SYS_TBLLST.ID` and the row id) |
| `option` | string | no | How the value is read (RSDU: `SYS_GTOPT.DEFINE_ALIAS`) |
| `scale` | int | no | Value multiplier; absent/0 = 1, negative inverts a discrete value |
| `name`, `type`, `uid` | string | no | Object name, type alias and GUID/mRID cached from the provider for display |
| `status` | `new` \| `edited` | no | Not yet exported: added (or its `ref` changed), or its `option`/`scale` changed; absent: as the provider has it (see `<deletedBindings>` below) |

An item has at most one binding of each kind (`ValidateBindings`).

```xml
<element id="12" class="Breaker" shape="41" layer="0" x="900" y="660" precision="2">
  <bindings>
    <binding source="rsdu" kind="equipment" ref="1023:5531" option="GLT_OBJECT_OPT_COMPLEX" name="Q1" type="OTYP_SWITCH"/>
    <binding source="rsdu" kind="meas1" ref="2011:88231" option="GLT_BOOL_OPT_INSTANT"/>
  </bindings>
</element>
```

On `<diagram>`, `<scheme source ref exported registered hash>` is the provider's scheme the diagram is linked and exported
to (RSDU: `VS_FORM.ID`), absent until the user links one; `exported` (RFC 3339, optional) is when the diagram was last
exported to it; `registered="true"` (optional) tells that an export of this diagram registered the scheme, so the
scheme's file name follows the diagram's path (a scheme linked from the provider keeps its own). `hash` (optional) is a SHA-256 of what that export sent (the components with their bindings and the static SVG without its generator comment), so that changes the export doesn't send, such as assigning mRIDs, don't count as changes since the export; absent for an export made before it was kept. One scheme belongs to at most one diagram. `<scheme>` is written right after `<editor>`, before `<object>` and
`<layers>`, so `ReadScheme` can read it from the head of a large file. `<object>` (a `<binding>`'s attributes) the object the whole diagram is bound to
(RSDU: `VS_OBJ_TUNE`).

`<deletedBindings>`, after `<object>`, lists the bindings the provider has that the next export deletes:
`<deleted item source kind ref>`, the `kind` binding with ref `ref` of item `item` (0: the diagram's `<object>`),
removed from it or replaced by one with another ref (then a `new` one). The editor keeps the bindings' `status`, the
items' `componentEdited` and this list on every edit; an export writes only what they name and clears them.

### 4.11 Functional hierarchy — `<functions>` / `<function>`

The diagram's IEC 81346 functional hierarchy: voltage levels, and the units (bays) in them. An element names its unit
with `function`, and its `name` holds its full reference designation: the unit's designation, `-`, the element's
IEC 81346-2 letter code and its number within the unit per letter code, e.g. `=E1=T1-QA1`. A file without
`<functions>` has no hierarchy.

```xml
<functions>
  <function id="501" kind="voltageLevel" code="E" number="1" voltage="3"/>
  <function id="502" parent="501" kind="transformer" code="T" number="1" pair="504"/>
  <function id="503" parent="501" kind="outgoingFeeder" code="H" number="3" digits="2" guessed="true"/>
  <function id="504" parent="505" kind="transformer" code="T" number="1" pair="502"/>
</functions>
```

| Attribute | Type | Req. | Meaning |
|---|---|---|---|
| `id` | int | yes | Function id (shared id space) |
| `parent` | id → `function` | no | The function it is part of (0 = top level: a voltage level) |
| `kind` | string | yes | `voltageLevel`, `incomingFeeder`, `outgoingFeeder`, `generator`, `transformer`, `busCoupler` (a bus section or coupler), `busbar` (a busbar system), `measuring` (a VT bay) or `other` |
| `code` | string | yes | Letter code, e.g. `E`, `T`, `H` |
| `number` | int | yes | Number; the designation is the parent's followed by `=` code number, e.g. `=E1=H03` |
| `digits` | int | no | The number's zero-padded width (absent = no padding) |
| `voltage` | id → `class` | no | A voltage level's voltage class |
| `pair` | id → `function` | no | A transformer unit's unit on the transformer's other side (the lower sides point to the higher one, the higher one to its first lower side), so they read as one transformer |
| `guessed` | bool | no | A feeder whose incoming/outgoing kind was guessed and not yet confirmed |
| `name` | string | no | The dispatch name of the connection, voltage level or busbar system, whatever the diagram's equipment names are (a connection's is its end element's: the line's, transformer's, generator's; a level's its voltage class's, with its busbar's name appended when several levels share the class). Never part of a designation; absent = none |
| `pinned` | bool | no | `true`: created or edited by hand (kind, code, number, merge). Designate never deletes it and keeps its kind and code; it may renumber it. Confirming a `guessed` feeder clears `guessed` only |

**The hierarchy is not the designations.** The hierarchy (voltage levels, busbar systems, connections and which element
belongs to which) comes from the topology and the element types alone, and building it (`BuildHierarchy`) never gives
or changes an element name or label; it only creates functions, assigns the elements that have none, and fills empty
function `name`s. Reference designations (`=E1=H03-QA1`) are a separate, optional step (`Designate`) that works on the
hierarchy that exists. A diagram uses designations when `<editor designationFormat>` is set (written when they are
assigned).

**Own branch and the pool.** In a part holding more than one connection end (two lines, a line and a transformer, a
load and a line, the banks of a filter group, ...) an element belongs to the end whose own branch it lies on: between
the end and the first junction another end's path joins. The elements that serve several ends (a shared run, the middle
breaker of a breaker-and-a-half diameter) belong to none and stay unassigned: the *pool* (`Hierarchy.Pool` per voltage
level, `Hierarchy.Unplaced` in no level). The user distributes the pool by hand.

**Pinned.** `pinned="true"` on an element means the user placed it. With a `function` it is a hand assignment that
Designate and BuildHierarchy never move. **Without a `function` it means the user decided: in no connection**: it stays
in the pool, and neither BuildHierarchy nor Designate assigns it (releasing the pin lets the next build do so). A pinned
element decides only itself; its neighbours are not affected.

The transformer itself belongs to the unit on its higher-voltage side.

### 4.12 Source parameters — `<sourceParams>`

The complete parameter data an element, connector, label or the diagram was imported from, verbatim, so that nothing
is lost where the format has no attribute for it. Optional; never affects rendering or topology. A wire split in two
keeps it on the piece that keeps the id. A set with role `import-decision` records a choice made at import that the
source does not hold (a PSCAD line end moved to the bus its name gives).

```xml
<sourceParams source="pscad">
  <set role="item" defn="master:xfmr-3p2w">
    <param name="Tmva" value="100.0" unit="MVA"></param>
  </set>
  <set role="definition" defn="case:T21_22_u">
    <text name="Computations">REAL  LS_11  = 0.965776068E-08*len</text>
  </set>
</sourceParams>
```

`source` names the tool; each `<set>` is one source component, with its `role` for the item (`item`, `wrapper`,
`row`, `attached`, ...) and `defn`; `<param>` carries its value as in the source, and a plain number's unit apart in
the optional `unit` (`value="100.0" unit="MVA"`; PSCAD's `100.0 [MVA]`). A value that is no plain number (an
expression, a variable, text) stays whole in `value` with no `unit`. Files written before `unit` existed keep the unit
inside `value`. `<text>` is a named block of source text. A label's `<sourceParams>` follows its text.

## 5. Topology

The electrical graph is expressed **only through node ids**:

```
 element port ──node──┐
 connector from/to ───┤  same node id  ⇒  electrically connected
 element port ──node──┘
```

- An element terminal is a `<port node="N">`.
- A connector joins its `from` node to its `to` node.
- A **junction** (a T-tap into a wire) is a single node referenced by three or
  more connector ends. The editor splits the tapped wire into two connectors
  at the tap so that the junction is always at a connector end, never mid-span.
  `Extract` does the same for an xsde2svg T-junction, a device lead or a wire
  end lying within 5 units of another wire's line mid-span: that wire is split
  there (an overhead line only for a grounding device at its substation end).
  A `JunctionPoint` (shape 7, the dot) is an explicit connection: `Extract`
  splits every wire running through it (overhead lines included) at the dot.
- An **unconnected wire end** is a node that no port references and only one
  connector end uses. This is legal (a wire left to be finished later).
- **Busbars** (`BusBarSection`) are one electrical node along their whole
  length:
  - in editor-drawn diagrams, each wire attached to a busbar adds a
    `<port name="k" node="N"/>` to the busbar (k = 1, 2, ...);
  - in `Extract` output, a busbar has **no ports**; every wire end lying on the
    busbar's geometry is merged into one shared node whose position is the
    busbar's first point. `Repair` (run by the editor on open and import)
    turns that into the editor's form: each point where a wire end or device
    terminal meets the busbar gets its own node there, a port of the busbar.
  A consumer that builds a network model should therefore treat a busbar as
  connected to (a) every node in its own ports and (b) every node that lies on
  its geometry.
- Switching devices are **not** open in the topology: a breaker in state `0`
  still has both ports connected to their nodes. Whether current flows is
  determined by the device's `state`, not by the graph.
- Node `x`/`y` and connector points are geometry only; `Load` never infers
  connectivity from coordinates. `Extract` does, once, when building the file,
  and so does `Repair`, which the editor runs when it opens or imports a
  diagram: zero-length wires are removed, every device gets exactly its
  shape's fixed ports (one per terminal, `"1"`…`"N"`), a busbar's shared node
  is split into one port node per connection point, a port Node is joined to
  a Node, wire or busbar lying exactly on it, wires are split at junction dots
  and at wire ends lying mid-span on them, and unused nodes are dropped.
  Existing nodes are otherwise never moved. `EnsureIDs` backfills `lastId` and
  renumbers colliding ids, and `InferSizeSteps` recovers an extracted
  element's `scale` from where its ports lie.

## 6. Class-specific attributes

These attributes live on `<element>` and are meaningful only for the listed
classes; elsewhere they are ignored.

### 6.1 Switching devices — `state`, `position`

| Attribute | Classes | Values |
|---|---|---|
| `state` | Breaker, Disconnector, LoadBreakSwitch, GroundSwitch, Sectionalizer, ShortCircuiter, PowerCircuitBreaker | `0` Open, `1` Closed, `2` Intermediate (Sectionalizer/ShortCircuiter/PowerCircuitBreaker: 0/1 only). Absent = unknown |
| `state` | FaultPassageIndicator | `0` not triggered, `1` triggered |
| `state` | Lamp | `0` off, `1` on |
| `state` | PowerflowIndicator | `0`/absent draws `→`, any other value draws `←` |
| `position` | withdrawable Breaker (43), withdrawable Disconnector (49), withdrawable Sectionalizer (50) | `0` Service, `1` Normal, `2` Test — the racking position, independent of `state` |

The state → color legend (`0:red, 1:lawngreen, 2:yellow` for switching devices)
is a renderer setting, not stored in the diagram.

In the rendered SVG a ground switch (54) is two groups inside its element group, coloured apart by consumers:
`<g data-terminal="1" data-voltage="…">` (the lead and the fixed contact on the network side) and `<g data-terminal="2">`
(the blade, the other contact and the ground mark; no `data-voltage`, gray). The `.xsld` has its one port as before,
and the older one-group SVG imports the same.

### 6.2 Points-based shapes — `<geometry>`

These shapes are drawn from their own `<geometry><point/>...</geometry>`
instead of a symbol template around `x`/`y`:

| Class (shape) | Points |
|---|---|
| BusBarSection (24) | 2+ vertices, polyline |
| Line (1), Road (335) | 2+ vertices, polyline |
| Polygon (16), Container (310) | 3+ vertices, closed polygon |
| Arc (9) | exactly 2: start, end (see `rx`/`ry`/`largeArc`/`sweep`) |
| Rectangle (3), SmallWindow (319), Picture (11), Button (113), WindowIcon (302), Table (312) | 2 opposite corners of the bounding box, any order |
| Arrow (2) | start, end — order matters, the arrowhead is at the second point |

A Circle (4) has no `<geometry>`: its center is `x`/`y` and its size `radius` (any positive value, e.g. `0.5`;
0 = 20). Older files store it by two bounding-box corners; `Load` converts them to the box's center and half its
larger side.

### 6.3 Decorative styling

| Attribute | Type | Used by | Meaning |
|---|---|---|---|
| `fill` | color | Rectangle, SmallWindow, Circle, Polygon, Container, JunctionPoint, PostPole, PackageSubstation (inner box), Table, Table2 (default cell fill) | Interior color; empty = `none` |
| `stroke` | color | Rectangle, Circle, Arrow, Line, Polygon, Arc, Road, Button, WindowIcon (default black), SmallWindow (default gray), Container (default gray), LampOnPole (default gray), ConnectorPoint (default magenta), PostPole, Table, Table2 | Border / line color |
| `strokeWidth` | number | Rectangle, Circle, Arrow, Line, Polygon, Container, Arc, Road, Button, Table, Table2 | Line width; 0 = default (1, or a thick default for Road) |
| `lineStyle` | enum | Line, Polygon, Container, Rectangle, Table, Table2 | `solid` (default), `dashed`, `dashDot` (Polygon: `solid`, `dotted`, `dashDot`; Container and Rectangle (border): `solid`, `dotted` (3,2), `dashed` (6,5)) |
| `styles` | string | Line | Modus composite style names, comma-separated as in the `.xsde` (`BadQuality,linked`). Those in the application's halo table (`SymbolLibrary.SetLineHalos`; sld-editor's `line_halos`) are drawn as a colored halo under the line; the rest are only kept |
| `haloColors` | string | Line | Halo colors changed from the default, `name:color` pairs comma-separated (`BadQuality:#ff0000`); a halo style not listed keeps its default |
| `doubleHeaded` | bool | Arrow | Arrowhead at both ends |
| `rx`, `ry` | number | Arc | The SVG arc's own radii |
| `rx` | number | Rectangle | Corner radius; 0 = square corners, capped at half the shorter side |
| `terminal` | enum | any symbol whose template has `{terminal:top|bottom}` (StaticVarCompensator) | `top` (default) or `bottom`: the side of the body the terminal is on; the anchor stays the terminal |
| `sides` | enum | AC/DC converter (`AcDcConverter`, 330005) | `AC/AC` (default, omitted: a back-to-back pole, the DC link inside), `DC/AC` or `AC/DC`: the kind of terminal 1 and terminal 2. An AC half is drawn "~" in the voltage colour of what its terminal meets (`data-voltage`), a DC half "=" in neutral grey; each half carries `data-terminal`. The middle "=" is drawn only for `AC/AC`. `DC/DC` does not exist (read as `AC/AC`). `terminal` `left`/`right` puts the terminals left and right |
| `terminal` | enum | TwoTerminalBox | empty (default): terminals above and below the box; `left` or `right`: left and right of it |
| `terminal` | enum | Device | `top` (default), `right`, `bottom` or `left`: the side its terminal is on as seen on the diagram, whatever its `orient` (`UprightTerminal`) |
| `largeArc`, `sweep` | bool | Arc | The SVG arc's own large-arc and sweep flags |
| `square` | bool | PostPole | Square marker instead of round |
| `radius` | number | Lamp, FaultPassageIndicator, JunctionPoint (default 3), PostPole, Fork (arm length, default 10), Circle (default 20) | Circle radius (PostPole square: half-width) |
| `propertyText` | string | PackageSubstation, EnclosedSubstation (e.g. rating `160`), FaultPassageIndicator (default `FPI`), any symbol whose template has `{text:default}` (e.g. StaticVarCompensator, default `SVC`; TwoTerminalBox, empty), Button, WindowIcon, Table, Container (caption) | Centered overlay text |
| `textColor` | color | Button (default white), WindowIcon (default black), Container (default white; `none` is an invisible caption), PowerflowIndicator, Table (default black) | Text / glyph color |
| `bold` | bool | Button, WindowIcon | Bold overlay text |
| `fillOff`, `fillOn` | color | Lamp | Colors for `state` 0 / 1 |
| `nType` | int | PackageSubstation | Appearance: `0` box-in-box (default), `1` triangle |
| `orient` | int | Table, Container | Rotates only the overlay text, not the box |
| `textSize` | number | Container, AutomationDevice, DisplayPanel, Button | Text font size; 0 = 14 (Container), 12 (AutomationDevice, DisplayPanel), 23 (Button) |
| `textDx`, `textDy` | number | Container | Caption anchor offset from the outline's top-left (min x/y of its vertices) |
| `textAnchor`, `textBaseline` | string | Container | Caption `text-anchor` / `dominant-baseline`; empty = `middle` |

### 6.4 PowerTransformer (47) — `<windings>`

```xml
<element id="20" class="PowerTransformer" shape="47" x="1560" y="890"
         autotransformer="true" vectorGroupLabel="Yn/Δ-11">
  <port name="1" node="166"/>
  <port name="2" node="163"/>
  <windings>
    <winding voltage="1" scheme="wyeN" grounding="solid" terminal="top"/>
    <winding voltage="2" scheme="delta" tapChanger="true"/>
  </windings>
</element>
```

- 2 to 4 `<winding>`s in order HV, MV, LV1, LV2: the position of a winding is its CIM end number
  (`TransformerEnd.endNumber`), end 1 the highest voltage and then descending, and it is the order of the vector group.
  It has nothing to do with terminal sequence numbers. Winding *i* uses port *i*.
- Where a winding is drawn is its `slot`, a separate thing from its position: see the table. Putting the windings in
  end order (the editor's "Reorder windings") moves only data, so each winding keeps its slot and the picture and the
  wires stay exactly as they were. A transformer drawn in order has no `slot` attribute at all.
- `autotransformer` (bool), `vectorGroupLabel` (free text, shown when non-empty).

| `<winding>` attribute | Values |
|---|---|
| `voltage` | id → `class`; each winding has its own voltage |
| `scheme` | `wye`, `wyeN` (wye with neutral), `delta`; absent = no glyph |
| `grounding` | `wyeN` only: `solid`, `isolated`, `resistor` |
| `tapChanger` | bool — regulated winding (only one arrow is drawn; the last wins) |
| `terminal` | Side of the lead in the local frame: `top`, `bottom`, `left`, `right`; absent = default for the winding count |
| `ratedU`, `ratedS` | Rated voltage (kV) and power (MVA) |
| `tapRatio` | Per-unit ratio on this winding's rated voltage, on the tapped winding |
| `r`, `x` | Series resistance and reactance (Ω) |
| `g`, `b` | Magnetizing conductance and susceptance (S) |
| `phaseAngleClock` | Vector group clock number, 0–11 |
| `mrid` | The CIM PowerTransformerEnd it was imported from (see §4.9) |
| `slot` | 1-based place of this winding's circle and lead in the symbol; absent = its own position. The slots of a transformer must be a permutation of 1..N, else they are all ignored. The ports follow the windings: port *i* sits at the lead of winding *i* in its slot |

The `ratedU` … `phaseAngleClock` rows are nameplate parameters (CIM `PowerTransformerEnd`); like
§6.6, each is optional.

### 6.5 Table2 (313) — grid

`x`/`y` is the top-left corner; no `<geometry>`.

```xml
<element id="30" class="Table2" shape="313" layer="0" x="100" y="100" stroke="black">
  <rows><row>20</row><row>20</row></rows>
  <columns><column>80</column><column>40</column></columns>
  <cells>
    <cell row="0" col="0" text="P, MW" bold="true" alignH="left"/>
    <cell row="0" col="1" text="12.5" fill="yellow" textColor="red"/>
    <cell row="1" col="0" colSpan="2" text="Line 1&#xA;Line 2" fontSize="14"/>
  </cells>
</element>
```

- `<row>` / `<column>` hold each row height / column width.
- `<cell>`: `row`, `col` (0-based top-left position), `text` (lines separated
  by a line break, `&#xA;`), optional `fill` and `textColor` (default black).
- `rowSpan` / `colSpan` (default 1) merge the cell with its neighbours below /
  to the right; the positions a merged cell covers have no `<cell>`. A grid
  position with no `<cell>` is not drawn.
- Font: `fontSize` in px (default 11, Modus's 8 pt × 1.4 as in xsde2svg),
  `bold`, `italic`, `underline` (`true`/absent).
- Alignment: `alignH` `left` / `right` (default center), `alignV` `top` /
  `bottom` (default middle). Text with several lines always starts at the top.

### 6.6 Electrical parameters — `<electrical>`

```xml
<connector id="30" kind="OverheadLine" voltage="1" layer="0" from="4" to="9">
  <point x="100" y="40"/>
  <point x="100" y="300"/>
  <electrical length="12.5" r="3.1" x="5.2" bch="0.00004"/>
</connector>
<element id="31" class="Breaker" shape="41" x="200" y="100" layer="0">
  <port name="1" node="5"/>
  <port name="2" node="6"/>
  <electrical ratedCurrent="1250"/>
</element>
```

Optional nameplate data, used by the CIM export. Every attribute is optional
and absent means unknown; an element or connector without any has no
`<electrical>`. Names and units follow CIM (IEC 61970-301). A transformer
keeps its parameters on each `<winding>` (§6.4) instead.

| Used by | Attributes |
|---|---|
| `OverheadLine`, `CableLine` connectors | `length` (km); `r`, `x`, `r0`, `x0` (Ω); `bch`, `gch`, `b0ch`, `g0ch` (S); values for the whole line |
| `Booster` | `ratedS` (MVA), `ratedU` (kV), `r`, `x` (Ω) |
| `Generator`, `SynchronousCompensator`, `SynchronousMotor` | `ratedS` (MVA), `ratedU` (kV), `minP`, `maxP` (MW), `minQ`, `maxQ` (Mvar) |
| `Capacitor`, `CapacitorBank`, `ReactorShunt` | `nomU` (kV), `bPerSection`, `gPerSection` (S), `maximumSections`, `normalSections` (int), `b0PerSection` (S, zero sequence) |
| `Reactor`, `ChokeCoil` | `r`, `x` (Ω) |
| Switching devices and fuses | `ratedCurrent` (A) |
| `BusBarSection` | `ipMax` (A) |
| `Load` | `p` (MW), `q` (Mvar), `nomU` (kV), `pExponent`, `qExponent` (voltage exponents) |
| `LinkToObject` connectors (as `EnergyConsumer`) | `p` (MW), `q` (Mvar) |
| `NetworkInfeed` | `minP`, `maxP` (MW), `minQ`, `maxQ` (Mvar) |
| `StaticVarCompensator` | `capacitiveRating`, `inductiveRating` (Ω), `slope` (kV/Mvar) |
| Sources (`Generator`, `SynchronousCompensator`, `SynchronousMotor`, `NetworkInfeed`) | `ratedS`, `ratedU`, `sourceMode` (`terminal` / `behindImpedance`: where `uSet`, `uAngle` apply), `uSet` (pu of `ratedU`), `uAngle` (degrees), `targetU` (voltage setpoint, pu), `p`, `q` (MW, Mvar; sign below), `r`, `x`, `r0`, `x0` (internal impedance, Ω at `ratedU`), `ideal` (`true`: no internal impedance) |

**Sign of `p` and `q`.** One convention on every item, CIM's load sign convention: positive is power drawn from the
network. A load that consumes has positive values; a source that produces has negative ones. Importers convert to it,
and exporters (CIM, others) convert from it.

When a wire is split, the piece that keeps the original id keeps its
`<electrical>`; the new piece has none.

## 7. Code tables

### 7.1 Element classes and shapes

`shape` is the xsde2svg ObjectType code. The shapes available for rendering
come from the element library (`sld-editor/backend/assets/elements/base.xsld`,
extendable per site); this is the default set.

| Class | Shape(s) | Ports | Notes |
|---|---|---|---|
| Breaker | 41, 43 (withdrawable) | 2 | `state`; 43 also `position` |
| Disconnector | 162, 71, 320006 (arc-extinguishing contact), 49 (withdrawable) | 2 | `state`; 49 also `position` |
| LoadBreakSwitch | 42 | 2 | `state` |
| Sectionalizer | 164, 50 (withdrawable) | 2 | `state` (0/1); 50 also `position`, and `mirror` moves the blade's square |
| ShortCircuiterNoGround | 163 | 2 | `state` (0/1) |
| DisconnectorFuse | 166 | 2 | `state` (0/1) |
| KnifeSwitch | 44 | 3 | pivot, left contact, right contact; `state`: unset/0 left, 2 right |
| KnifeSwitch3 | 175 | 3 | `state`: 1/unset middle, 0 left, 2 right |
| PowerCircuitBreaker | 399 | 2 | `state` (0/1) |
| GroundSwitch | 54 | 1 | `state` |
| ShortCircuiter | 398 | 1 | `state` (0/1) |
| Fuse | 203, 154 (withdrawable) | 2 | |
| Fork | 26 | 3 | vertex + both arm tips; `radius` = arm length (default 10) |
| Chassis / HalfChassis | 51 / 52 | 2 / 1 | |
| Starter | 76 | 2 | |
| PowerTransformer | 47 | 2–4 | `<windings>` (§6.4) |
| Booster (voltage regulator) | 6 | 2 | `tapChanger` (bool) draws the regulation arrow |
| CurrentTransformer | 34 | 2 | |
| VoltageTransformer | 55 | 1 | |
| ChokeCoil / Reactor / ReactorShunt | 33 / 37 / 397 | 2 / 2 / 1 | |
| SurgeArrester | 35, 29, 168 (grounded) | 1–2 | |
| Capacitor / CapacitorBank | 388 / 172 | 2 / 1 | |
| Resistor | 156 | 2 | |
| BlockingFilter | 389 | 2 | line trap; terminals at the ends (±10, 0) |
| Thyristor | 157 | 3 | anode, cathode, gate |
| Generator | 173 | 1 | |
| SynchronousCompensator | 174 | 1 | |
| SynchronousMotor | 39 | 1 | |
| Ground | 31 | 1 | |
| CableConnector / CableJoint | 56 / 32 | 2 | |
| PowerPole | 146 | 2 | a pole on an overhead line; terminals at the lead tips (0,±10) |
| AnchorPole | 19 | 1 (center) | metal anchor/angle pole of a pole-by-pole diagram; `mirror` points the apex left |
| JunctionPoint | 7 | 1 | `radius`, `fill` |
| NonIntersection (wire jump) | 14 | 2 | |
| BusBarSection | 24 | 0+ | `<geometry>`; see §5 |
| PackageSubstation / EnclosedSubstation | 385 / 386 | 1 | `propertyText`; 385 also `nType`, `fill` |
| Lamp | 106 | 0 | `state`, `fillOff`, `fillOn`, `radius`; no voltage |
| LampOnPole | 320002 | 0 | `stroke` (its color, default gray), `orient`; no voltage |
| LED | 320007 | 0 | `voltage`, `orient`, `mirror`, `scale` |
| ConnectorPoint | 10 | 1 | a connection point (a 10x10 square), its port at the center; `stroke` (its color, default magenta); no voltage |
| ConnectorArrow | 83 | 1 | port at its tail (the anchor); `orient` (any angle, 0 = right), `length` (default 30), `stroke` (line, default coral), `headStroke`/`fill` (arrowhead, default dimgray/white); no voltage |
| FaultPassageIndicator | 320003 | 0 | `state`, `radius`, `propertyText`; SVG: the FPI legend as `data-stroke-style` (ring) and `data-fill` (text) via `{fpiStrokeAttr}`/`{fpiFillAttr}`, recolored live by rdss-dms |
| Load | 330001 | 1 | Editor's own symbol (consumer) |
| NetworkInfeed | 330002 | 1 | Editor's own symbol (outside network) |
| StaticVarCompensator | 330003 | 1 | Editor's own symbol; `propertyText` (default `SVC`, template `{text:SVC}`), `terminal` (`top` default, `bottom`: the box above the terminal; template `{terminal:top|bottom}`) |
| Device | 130 | 1 | energy meter; its terminal is on the side `terminal` names on the diagram, `orient` turning only the square (template `{terminalSide:top|right|bottom|left}` inside the counter-rotated group); `propertyText` (default `Wh`, template `{text:Wh}`) |
| TwoTerminalBox | 330004 | 2 | Editor's own generic in-line box, never turned (no `orient`); port 1 above and port 2 below it, or with `terminal` `left` (or `right`) port 1 left and port 2 right of it (template `{terminalAxis:vertical|horizontal}`); `propertyText` (empty by default, template `{text:}`); no CIM equipment, the CIM export passes its connection through |
| PowerflowIndicator | 320001 | — | decorative; `state` = direction, `textColor`; SVG `data-text="0:→,1:←"`, the glyph per state for rdss-dms |
| Line / Road | 1 / 335 | — | decorative; `<geometry>` |
| Polygon | 16 | — | decorative; `<geometry>` |
| Container | 310 | — | decorative; `<geometry>`, caption `propertyText` + `text*` |
| Arc | 9 | — | decorative; `<geometry>` + `rx`/`ry`/`largeArc`/`sweep` |
| Rectangle / Arrow | 3 / 2 | — | decorative; `<geometry>` (Rectangle: + `rx` corner radius, `lineStyle` border) |
| Circle | 4 | — | decorative; center `x`/`y`, `radius` |
| Button | 113 | — | decorative; `<geometry>`, `propertyText`, `textSize` (default 23) |
| AutomationDevice | 103 | — | decorative two-state tile; `<geometry>`, `state` (1 On, else Off), `fillOff`/`fillOn`, `propertyText`/`propertyTextOn`, `textColor`/`textColorOn`, `stroke` (border, default black), `textSize` (default 12), `bold` |
| DisplayPanel | 102 | — | AutomationDevice's fields; fill and border default to gray |
| Device | 130 | — | energy meter: square, line and upright "Wh" in the voltage color; `orient`, `voltage` |
| ZoneDivision | 60 | 2 | zone boundary on a wire: stroke from the anchor (port 1) to 10 below it (port 2) under a magenta "Z"; conducting (CIM pass-through) |
| WindowIcon | 302 | — | decorative; `<geometry>`, `propertyText`; fixed 1px border |
| SmallWindow | 319 | — | decorative; `<geometry>`, `fill`, `stroke` (default gray); fixed 1px border |
| Picture | 11 | — | decorative; `<geometry>` frame, `<image>` child holding the picture as a data URI (`data:image/...;base64,...`); shape 12 imports as 11 |
| PostPole | 292 | — | decorative; `radius`, `square` |
| PowerPlant | 38 | 1 (center) | network-map pictogram; `nType` 0 thermal (lower half hatched), 1 hydro (a diagonal triangle hatched; `mirror` the other diagonal); `radius` half side (0 = 20) |
| Substation | 360 | 1 (center) | network-map pictogram; `radius` (0 = 20), `<sectors><sector voltage=".."/>…</sectors>` 1–4 sector fills (voltage class ids), outline in the element's `voltage` |
| Table / Table2 | 312 / 313 | — | decorative; §6.2, §6.5 |

The "Ports" column is the usual count (measured over the existing corpus); the format itself does not enforce it.

**CIM classes.** Which CIM class an element exports as, and which symbol a CIM class imports as, is not
in the file: the application gives slddoc a `CIMClassTable` (sld-editor's `cim` configuration). Its list for the
element's shape gives the default CIM class and the others `cim` may choose; a shape with no list is not exported.

### 7.2 Connector kinds

| `kind` | xsde2svg code | Meaning / rendering |
|---|---|---|
| `BusWork` | 21 | Buswork / generic wire between equipment (default) |
| `OverheadLine` | 22 | Overhead line; `<g>`-wrapped with `data-name`. In the editor it can only be tapped at its two ends |
| `CableLine` | 23 | Cable line; `<g>`-wrapped with `data-name`, dash pattern from `lineStyle` |
| `LinkToObject` | 28 | Object link; heavier line with an arrowhead at the `to` end |

Labels (`<label>`) are xsde2svg code 5 and digital devices code 134; they have
their own sections rather than being elements.

## 8. Legacy values rewritten on load

`Load` silently upgrades a few values older files may still contain; the new
value is written on the next save.

| Where | Old value | New value |
|---|---|---|
| `connector/@kind` | `ObjectLink` | `BusWork` |
| `connector/@kind` | `BusbarWire` (an old Extract bug for code 21) | `BusWork` |

## 9. Complete example

Two busbar sections joined by a disconnector and a breaker, with an overhead
line leaving the second bus and a label on the breaker. The Breaker (41) and
Disconnector (162) symbols have their terminals at local `(0,-10)` / `(0,10)`,
so an unrotated one at `y` has terminals at `y-10` and `y+10`.

```xml
<?xml version="1.0" encoding="UTF-8"?>
<diagram width="400" height="300" lastId="16">
  <editor gridSpacing="10" snap="true" showGrid="true" background="#12161d" defaultVoltage="1"/>
  <layers>
    <layer id="0" name="Base"/>
  </layers>
  <voltageClasses>
    <class id="1" name="110 kV" color="#00b4ff"/>
  </voltageClasses>
  <stateColors>
    <state state="0" color="red"/>
    <state state="1" color="lawngreen"/>
    <state state="2" color="#c9a800"/>
    <state state="3" color="magenta"/>
  </stateColors>
  <nodes>
    <node id="2" x="200" y="100"/>
    <node id="3" x="200" y="120"/>
    <node id="4" x="200" y="140"/>
    <node id="5" x="200" y="160"/>
    <node id="6" x="200" y="200"/>
    <node id="7" x="120" y="200"/>
    <node id="8" x="300" y="280"/>
  </nodes>
  <elements>
    <element id="9" class="BusBarSection" shape="24" name="1 bus 110 kV" voltage="1" layer="0" x="175" y="100">
      <port name="1" node="2"/>
      <geometry>
        <point x="100" y="100"/>
        <point x="250" y="100"/>
      </geometry>
    </element>
    <element id="10" class="BusBarSection" shape="24" name="2 bus 110 kV" voltage="1" layer="0" x="175" y="200">
      <port name="1" node="6"/>
      <port name="2" node="7"/>
      <geometry>
        <point x="100" y="200"/>
        <point x="250" y="200"/>
      </geometry>
    </element>
    <element id="11" class="Disconnector" shape="162" name="QS-1" voltage="1" layer="0" x="200" y="110" state="1">
      <port name="1" node="2"/>
      <port name="2" node="3"/>
    </element>
    <element id="12" class="Breaker" shape="41" name="Q-1" voltage="1" layer="0" x="200" y="150" state="0">
      <port name="1" node="4"/>
      <port name="2" node="5"/>
    </element>
  </elements>
  <connectors>
    <connector id="13" kind="BusWork" voltage="1" layer="0" from="3" to="4">
      <point x="200" y="120"/>
      <point x="200" y="140"/>
    </connector>
    <connector id="14" kind="BusWork" voltage="1" layer="0" from="5" to="6">
      <point x="200" y="160"/>
      <point x="200" y="200"/>
    </connector>
    <connector id="15" kind="OverheadLine" name="Overhead line-15" voltage="1" layer="0" from="7" to="8">
      <point x="120" y="200"/>
      <point x="120" y="280"/>
      <point x="300" y="280"/>
    </connector>
  </connectors>
  <labels>
    <label id="16" for="12" layer="0" x="215" y="155" size="12">Q-1</label>
  </labels>
</diagram>
```

Reading the topology:

- node 2 — bus 1 and QS-1 terminal 1 (the disconnector sits directly on the bus);
- QS-1 (closed) — node 2 ↔ node 3; wire 13 — node 3 ↔ node 4;
- Q-1 (open) — node 4 ↔ node 5; wire 14 — node 5 ↔ node 6, a tap on bus 2;
- overhead line 15 — leaves bus 2 at node 7 (a second tap, joined to node 6
  through the busbar itself) and ends unconnected at node 8.
