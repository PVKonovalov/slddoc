# Release notes

Earlier history is in the commit messages and in sld-editor's RELEASE.md.

- 2026-12-28: Ground switch (54) import: true anchor and port for every drawing form, size step, mirror.
- 2026-12-28: Ground switch (54) SVG in two halves: format note; old and new forms import alike (tests).
- 2026-12-16: AC/DC converter (`ClassAcDcConverter`, shape 330005, CIM `CsConverter`): `Element.Sides`, a renderer that draws
  each terminal's half as its own `data-terminal` group with the voltage of what the terminal meets, and `SideTerminals`.

- 2026-12-06: `SourceParam.Unit` (`unit` attribute of `<param>`, XSLD_FORMAT §4.12): the PSCAD import stores a plain
  number and its unit apart ("100.0" and "MVA") instead of "100.0 [MVA]"; `SplitUnit` does the split, and a value that
  is no plain number stays whole. Older files load unchanged.

- 2026-12-05: Page title: `Diagram.Title` (`title` attribute of `<diagram>`), read by extraction from the SVG's
  top-level `<title>` (xsde2svg 1.4.31) and written there by a static render; the canvas render leaves it out.

- 2026-12-03: Model fields for power-flow data and imported source data: `Diagram.Frequency`, `SourceParams`
  (`<sourceParams>`, XSLD_FORMAT §4.12) on the diagram, elements, connectors and labels, source fields on `Electrical`
  (`sourceMode`, `uSet`, `uAngle`, `targetU`, `ideal`), `b0PerSection`, `pExponent`, `qExponent`,
  `TransformerWinding.TapRatio`; a split wire's new piece gets no source parameters. `PSCADTopology.Taps` reports which
  constant blocks really drive a transformer's tap input.

- 2026-12-03: PSCAD case (`.pscx`) reading, first step of the import (sld-editor's `docs/PSCX_FORMAT.md`): new package
  `internal/pscx`, re-exported (`ParsePSCAD`, `ConnectPSCAD`, `PSCADPortTable`): parser, unit parsing, orient transform,
  component port table and topology rebuilt from the drawing (buses, wires, signal wires, grounds, meters in series,
  line modules, coupled PI sections), open ends and line name conflicts. The public IEEE 9/30/39/118 cases are test
  fixtures.

- 2026-11-25: `DesignationPlan.Levels` (`LevelMember`): the elements in scope in no unit (no letter code, or no unit
  found) whose voltage level has a function, with that function, so a caller can place them under their voltage level.

- 2026-11-23: `DesignationRow.Isolated`: the element's unit reaches no busbar, in a diagram that has busbars.

- 2026-11-23: `DesignateOptions.UniqueNumbers` numbers each letter code across the whole diagram instead of per unit (so
  the product part alone names an element); a kept number that would repeat its letter code is renumbered. Elements are
  numbered in unit reading order, then along the energy flow, then in reading order.

- 2026-11-23: Functional hierarchy (IEC 81346): `<functions>` / `<function>` (`id`, `parent`, `kind`, `code`, `number`,
  `digits`, `voltage`, `pair`, `guessed`), the element's `function` attribute, and
  `<editor designationFormat designationLayer>` (XSLD_FORMAT §4.11); files without them load as before, and `EnsureIDs`
  covers function ids and their references. New `internal/designate`, exported as `Designate`: builds the hierarchy from
  the topology (voltage levels as switchgear joined without transformers or lines; bays traced from each busbar without
  passing another busbar, a transformer or a line; classified as transformer, generator, bus coupler/section, measuring,
  incoming or outgoing feeder — a line feeder on its network's highest voltage level is a guessed incoming one;
  collinear busbar sections joined by a bay are one busbar system; a transformer belongs to its higher-voltage side's
  unit, the units on both sides share its number and are paired) and numbers the equipment per letter code within its
  unit along the energy flow, then in reading order. Existing units and numbers are kept, new ones take the next free
  number; renumbering is on request. Tests on synthetic diagrams.

- 2026-11-19: Button (113): `TextSize` is its text size (`ButtonFontSize`, 23, when unset), read by Extract from the
  drawn `font-size` and drawn by Render, with the text 2px below the box's center as xsde2svg draws it. New
  `button_test.go`.

- 2026-11-19: Extract: every two-terminal device reads `Position` from `data-trolley` (was only a withdrawable fuse); a
  Chassis (51) racked out to Service is `Mirror` when its body is shifted to -x (`chassisRackedOutLeft`), and 51 joins
  `sourceMirrorShapes`. New `chassis_test.go`.

- 2026-11-19: Extract reads `Scale` from xsde2svg's `data-scale` and `Mirror` from `data-mirror` (1.4.28) for every
  element (`applySourceAttrs`; mirroring only for the shapes in `sourceMirrorShapes`); a lead shape and a power
  transformer use them before their drawing. `MaxSizeStep` and `SizeSteps` go up to 5. New `sourceattrs_test.go`.

- 2026-11-19: Power transformer (47): `UsesSizeStep` now includes it; Render draws it at its size step (`scale()`,
  stroke widths kept), keeps the winding marks and the regulation arrow unmirrored as xsde2svg does, and puts the arrow
  in a `<g data-tap-changer>`; `SymbolTerminals` scales its terminals. Extract reads `Scale` (circle radius, Scale(s,
  22), or `scale()`), `Mirror` (winding layout, or `scale(-1,1)`), each winding's `Terminal` when not the default, and
  `TapChanger` (`data-tap-changer`, or an older xsde2svg's loose arrow after the group: winding 1); the anchor of an
  unrotated one accounts for size and mirroring. New `transformer_size_test.go`.

- 2026-11-19: Extract: a Sectionalizer (164) gets `Mirror` (the filled arrow on the +x side of the unrotated drawing, as
  xsde2svg draws `xMirror`; or this editor's `scale(-1,1)`) and its terminals at the ends of its legs (xsde2svg's for a
  `distance` over 2, or this editor's leads), so `Span` follows; new `sectionalizer_mirror_test.go`.

- 2026-11-19: Extract: a withdrawable fuse (154) gets `Position` (from `data-trolley`, or from the drawing of an older
  xsde2svg: a shifted body is Service, reversed inner chevrons are Test) and `Scale` (from a `scale()` or its chevron
  tips, ±Scale(s, 31)); new `fuse_test.go`.

- 2026-11-19: Render: Table (312) and Table2 (313) drop `data-voltage` from their `<g>` (a table has no voltage); the
  render tests check that a table has none.

- 2026-11-19: Table2: `TableCell` gets `RowSpan`/`ColSpan` (merged cells), multi-line `Text`, `FontSize`, `Bold`,
  `Italic`, `Underline`, `AlignH`/`AlignV` (`TableCellFontSize`, `Spans`). `WriteTable2` draws a merged cell as one path
  and places the text as xsde2svg's element_313/TableCaption do (lines as `<tspan>`s); `parseTable2` reads them all
  back. Both test tables (merges in every direction, all alignments, bold sizes) now give xsde2svg's markup exactly.
  `XSLD_FORMAT.md` §6.5 updated; new `table2_test.go`.

- 2026-11-19: Extract: an Arrow (2) whose path comes back to its start point (the starting chevron of a double-headed
  arrow, as xsde2svg and `writeArrow` draw it) gets `DoubleHeaded`; before, it was never set. New `arrow_test.go`.

- 2026-11-18: Export statuses: `Binding.Status` (`new`/`edited`), `ComponentEdited` on elements, connectors, labels and
  digital devices and `Diagram.DeletedBindings` (`<deletedBindings><deleted item source kind ref/>`), saved in `.xsld`
  and checked by `ValidateBindings`; the editor uses them to export only what changed.

- 2026-11-18: Sectionalizer (164) in an older xsde2svg's SVG, drawn as flat paths of only its current state (no
  visibility-swapped state groups), is read by `Extract`: state from the paths' `data-state`, position from the top tick
  (10 wide when Closed, 8 when Open). It failed to import before.

- 2026-11-18: Code 320006 (arc-extinguishing contact, xsde2svg 3206) is read by `Extract` as a two-terminal
  Disconnector with its state.

- 2026-11-18: Shape 60 (Zone division, `ClassZoneDivision`): a conducting two-terminal marker; `Extract` reads
  xsde2svg's bare `<path>` with its two ends as the terminals, and the CIM export treats it as a pass-through.

- 2026-11-18: Shape 130 (Device, `ClassDevice`): `Extract` reads xsde2svg's bare `<path>` and takes the untyped
  `<text>Wh</text>` right after it as part of the device, not a free label; this library's own output is a `<g>`.

- 2026-11-18: Shape 102 (Display panel, `ClassDisplayPanel`): Automation device's two-state tile with gray fill and
  border by default; rendered and extracted by the shared `writeStatusTile` / `parseStatusTile`.

- 2026-11-18: Shape 71 (Railway connection, disconnector) is its own type: `Load` no longer rewrites it to 162. Both are
  Disconnectors drawn alike; elements already saved as 162 by the former rewrite stay 162.

- 2026-11-17: `ComponentType` (`componentType` attribute) on elements, digital devices, labels and connectors: the
  provider's component type the item is exported as (`XSLD_FORMAT.md` §4.10).

- 2026-11-17: `Label` and `Connector` carry `Bindings`, `Precision` and `Features` like `Element`; `ValidateBindings`
  checks them. A label writes its `<bindings>` after its text only when bound, so unbound labels are saved unchanged
  (`XSLD_FORMAT.md` §4.10).

- 2026-11-17: `SchemeRef.Registered` (`registered` attribute): the scheme was registered by an export of the diagram,
  so its file name follows the diagram's path. Documented in `XSLD_FORMAT.md`.

- 2026-11-17: `SchemeRef.Exported` (`exported` attribute, the time of the last export) and `ReadScheme`, which reads
  only
  the `<scheme>` of an `.xsld` header without loading the diagram (`XSLD_FORMAT.md` §4.10).

- 2026-11-17: SCADA bindings in the model (`XSLD_FORMAT.md` §4.10). `Binding` (`source`, `kind` — `equipment`,
  `meas1`, `meas2`, `jump` —, `ref`, `option`, `scale`, cached `name`/`type`/`uid`) links a diagram item to an object
  of a SCADA data provider; `Element` and `DigitalDevice` get `Bindings` (`<bindings><binding .../></bindings>`),
  `Precision` and `Features`; `Diagram` gets `Scheme` (`<scheme source ref>`, the provider's scheme it is exported to)
  and `Object` (`<object>`, the object the whole diagram is bound to). `ValidateBindings` checks kinds, non-empty
  source/ref and at most one binding of each kind per item. All new fields are optional: a diagram without bindings
  saves exactly as before (`bindings` added to `Save`'s empty-wrapper list, and a `<digitalDevice>` left empty by it
  is written self-closing again; checked by loading and saving 910 `.xsld` files with the previous and the new library:
  byte-identical). Not rendered; `Extract`, `Repair` and CIM ignore them. - **Tests:** `TestBindingsXMLRoundTrip`,
  `TestBindingsJSONRoundTrip`, `TestBindingsAbsentWriteNothing`,
  `TestValidateBindings`.

- 2026-11-10: Line halos come from the application. The built-in halo table is gone:
  `SymbolLibrary.SetLineHalos(LineHalos)` sets which composite styles `Render` draws as a halo, in which default color,
  and with a background stripe (`Gap`); with none set, no halo is drawn. `Extract` recognises halos in markup without
  `data-styles` by xsde2svg's own colors (`Xsde2svgLineHaloColors`), and now keeps every `data-halo` color in
  `HaloColors`; `DropDefaultHaloColors` removes those equal to the application's defaults. Blinking (`LineBlinkStyles`,
  the `<animate>` line) is removed. - **Test:** `TestRender_LineStyles`.

- 2026-11-10: `Element.HaloColors` (`<element haloColors="name:color,...">`, `XSLD_FORMAT.md`): per-line halo colours
  overriding `LineStyleHalos` (`LineHaloColor`). `Render` marks each halo with `data-halo="<style>"`, and `Extract`
  reads back the colours that differ from the default; a Line now takes all untyped polylines just before it as its
  halos. - **Test:** `TestRender_LineStyles`.

- 2026-11-10: Line (shape 1) composite styles. `Element.Styles` (`<element styles="...">`, `XSLD_FORMAT.md`) keeps a
  Line's Modus composite style names. `Extract` reads them from xsde2svg's new `data-styles`, or from its halo colors in
  older markup; until now the halo polylines were dropped. `Render` draws them as xsde2svg does: the six halo styles
  (`LineStyleHalos`) as a wider colored line under the line (the overload style with a background stripe inside), and
  the two blinking ones (`LineBlinkStyles`: alarm red/black, unacknowledged yellow/green) as a line on top whose stroke
  alternates every second (SMIL `<animate>`, Static only). Only the line itself carries the id. In Interactive mode a
  styled line is one `<g>` with the id, and the blinking line shows its first color. `withItemAttrs` now puts
  `data-layer`/`data-group` on every top-level node of a fragment, so a styled line's halos follow its layer. Other
  style names are only kept. - **Tests:** `TestExtract_LineStyles`, `TestRender_LineStyles`.

- 2026-11-10: `Extract` reads short-circuiters (398) at orientation 0. xsde2svg writes no `rotate()` for them, and
  `parseShortCircuiter` failed on each one, leaving a red "Missing: Short-circuiter (398)" label in its place.
  `shortCircuiterAnchor` now takes the anchor from the end of the closed-state bar (`M x y-y6 v y6`), or from the lead
  (11:8 ratio) when that group is missing. - **Test:** `TestParseShortCircuiter_Unrotated`.

- 2026-10-30: `Label.Italic` and `Label.Underline` (`<label italic="true" underline="true">`, `XSLD_FORMAT.md` §4.6):
  rendered after bold as xsde2svg writes Modus `fontStyle` (`text-decoration: underline;`, `font-style:italic;`), and
  read back by `Extract` from a `<text>` style. - **Test:** `TestExtract_LabelUnderlineItalic`.

- 2026-10-30: Source split into directories. The flat package is now internal packages `internal/model`, `svgtree`,
  `render`, `extract`, `repair` and `cim`, and the root `slddoc` package re-exports their API (`slddoc.go`: type
  aliases, constants and wrappers), so consumers are unchanged; sld-editor and sld-svg build and pass their tests as
  before. Each package imports only the ones it builds on (model, svgtree ← render ← extract, repair ← cim). Helpers
  shared across packages are exported inside `internal/` (e.g. `model.FmtNum`, `repair.SymbolTerminals`,
  `svgtree.RawNode`); the public API gains only `Point.Add`. Moved to break cycles: `fmtNum` to `model`, `SymbolLibrary`
  and the layer `<metadata>` writer to `render`, lead inference (`inferLeads`) to `extract`, and tests that call a
  higher package (render tests that extract, label tests that export CIM) into that package. Added examples:
  `example_test.go` (godoc examples for Repair, Load/Save, Render, Extract, ExportCIM/ImportCIM) and
  `examples/xsld2svg`, `examples/svg2xsld` (trimmed sld-svg `svg-sld render`/`extract`) with a synthetic
  `examples/testdata/feeder.xsld` and `symbols.xml`.

- 2026-10-30: `EditorSettings.JumpSameVoltage` (`<editor jumpSameVoltage="true">`, `XSLD_FORMAT.md` §3.2): sld-editor's
  Settings option to put a wire jump also where two buswork wires of the same voltage class cross. A `*bool`: absent
  means the editor's configured default, so an explicit `false` is kept. Only round-tripped. - **Test:**
  `TestEditorSettings_JumpSameVoltageRoundTrip`.

- 2026-10-28: Fix example diagram names

- 2026-10-27: Added `CLAUDE.md` (an index plus the rules the code can't show, with a sibling-repository table:
  sld-editor, sld-svg, xsde2svg, rdss-dms, CIM interop tools) and this `RELEASE.md`.

- 2026-10-27: Auto-layout transformer leads keep two rules (`transformers()` and `leadClear` in `cimlayout.go`). First,
  a lead never crosses or runs along its own node's wires, or itself. Second, it passes over no symbol, and reaches its
  transformer only in its last segment, from outside. The straight and one-jog shortcuts now take that check, and a lead
  coming from the far side goes around. `route` treats the lead's own node's wires as solid, and `symbolBox` makes a
  transformer's box across its axis half its terminal span plus half the reach. A lead with no clear route is drawn
  anyway and noted in `CIMPage.Warnings` (`cimImporter.layoutWarnings`). Test: `TestAutoLayoutTransformerLeads`.

- 2026-10-27: Transformer winding voltages (`cimwindings.go`). `CIMSameVoltageTransformers(docs)` lists the transformers
  whose windings (two or more) all have one voltage, giving each end's mRID, end number, name, kV and `ratedU`.
  `CIMImportOptions.WindingVoltages` (end mRID → kV) is applied before anything is drawn. The end takes a BaseVoltage of
  that voltage (the model's own, else a new one). Everything joined to it without passing a transformer moves to a
  VoltageLevel of that voltage in the same substation, and a line with its own BaseVoltage takes the new one. A side
  that reaches another winding of the same transformer keeps its voltage, with a warning on the first page. `ImportCIM`
  's parsing and indexing moved to `newCIMImporter`. Test: `TestCIMWindingVoltages`.

- 2026-10-27: Auto-layout spacing from hand-drawn diagrams. Bay pitch is 9 grid steps up to `layoutWideKV` (20 kV) and
  `layoutWideColumns` (12) above, per band (`layBand.colW`), and the columns of one bay are `layoutLegColumns` (6)
  apart, from a per-band table of column positions (`layBand.xs`, `columnXs`). `layoutLevel` is 6, was 8. Busbars run 2
  steps past their outermost bays. Device names sit on the device's row (baseline +g/2) and are staggered by column only
  when too long for the gap (`name`). Bay columns are recorded per region (`layRegion.cols`) and moved with it, so
  `columnX` holds for any pitch after `arrange`. Ring links are checked with `leadClear` and fall back to `route`, then
  to a warning. A transformer lead whose side run is blocked, with no way around, goes to `route` first. `wireNode`
  joins the pieces of a node by the nearest way that crosses no device (`clearOfSymbols`). Test:
  `TestAutoLayoutSpacing`.

- 2026-10-27: Earthing taps. `earthingChain` finds an earthing branch on a bay's node: a `GroundDisconnector` or
  `Ground` (with only a ground beyond), or a `Disconnector`/`Switch`/`LoadBreakSwitch`/`Fuse` leading only to one.
  `cell` keeps such a branch out of the bay's tree (`layCell.taps`). `tapsAt`/`tap` draw it sideways off its node, the
  first branch right and the next left, with `deviceSide` turning each device. `columnXs` widens the gap to the next bay
  by the taps' reach (`tapLength`). `leadClear` no longer counts names as obstacles. A lead that keeps the rules is
  drawn without a warning even when the router found no way. Test: `TestAutoLayoutEarthingTaps`.

- 2026-10-27: Auto-layout bands in rows (`bandTiers`, `balanceTiers`, `windingVL`). Every band a transformer steps down
  to goes one row under the band of the transformer's highest winding. A three-winding transformer's middle band, when
  it feeds no transformer, may move up beside the highest when that shortens the longer row. Bands no transformer
  reaches go on the lowest row. A row's bands are drawn side by side from the left, with level busbars, their own
  corridor ranges (`layBand.upOff`/`downOff`) and one transformer row under them; `layBand.xs` starts at the band's x.
  `goesUp` sends a transformer bay towards its transformer's row (`tierOf`). `placeBlocks` keeps blocks on their drawn
  row and only pushes them right, clear of what is placed. Bands with no groups are dropped, and a band reserves a
  transformer row only when a transformer stands under it. `endTransformer`/`inlineTransformer` end a bay with a
  transformer that reaches the page at one node, falling back to a transformer row when no bay drew it. `layoutError`
  adds `layoutPageWeight` × (page width + height). Tests: `TestAutoLayoutThreeWindings` (35 and 10 kV share a row).

- 2026-10-28: Foreign CIM layouts (`cimforeign.go`, `cimimport.go`). `faceConnections` now covers one-terminal devices:
  `faceAway` turns one whose symbol points at the nearest thing on its node (`nearestOnNode`, which `distToNode` now
  wraps) to the turn pointing most away from it. `wireNode` prefers a straight drop onto a busbar of the hub
  (`cimPart.rails`, `dropOnto`) that runs over no symbol, before the nearest way. Before, `cimPart.nearest` checked
  ports before segments, so a tie went to a neighbour's port. Test: `TestImportCIMPointLayoutFacesAndDrops`.

- 2026-10-28: No built-in CIM class mapping any more: `CIMClassTable` holds both directions and comes only from the
  application (sld-editor's `cim` configuration). `NewCIMClassTable(shapes, export, draw)` checks both lists and returns
  the shapes exported as equipment that the export list leaves out. Removed: `cimEquipmentShapes`, `cimAlternatives`,
  `builtinLinkCIM`, `CIMClasses`, `ConnectorCIMClasses`.
- `cimClasses` keeps each element class's role and its family of writable CIM classes (`famSwitch`, `famMachine`,
  `famInjection`, `famShunt`, `famAux`, `famSeries` or its own class).
- Export: a shape with no row, or links to object without a `"28"` row, are not exported (`notExported`).
- Import: `shapeFor(o)` reads the table, with `cimVariant` choosing a `Class.variant` row (condenser, motor, generator,
  reactor) in place of the hard-coded switch in `element()`. Equipment of a class with no row becomes a `placeholder`: a
  red Rectangle (shape 3) at its layout position, captioned with its CIM class, no ports, counted in `Report.Skipped`
  and noted in `CIMPage.Warnings`.
- Tests run with `cimtable_test.go`'s table (`testImport`, `testExport`). New: `TestImportCIMPlaceholder`;
  `TestCIMClassTable` covers the import rows and the unlisted shapes.

- 2026-10-28: `CIMHeaders(docs)` reads each document's `md:FullModel` header (`CIMHeader`: profiles, description,
  modelingAuthoritySet, created); `CIMLayoutHeader` picks the Diagram Layout document's, else the first.
  `CIMAuthoritySet` exports the authority `ExportCIM` writes. Test: `TestCIMHeaders`.

- 2026-10-28: Labels turn. `Label.Rotate` (`rotate` attribute, clockwise degrees in (−180, 180], `labelRotation`).
  `textToLabel` reads a `<text>`'s single `rotate(a[,cx,cy])` (`textRotation`): xsde2svg turns a Modus text about its
  origin, and the label's anchor moves to where the turn takes it, the angle then being about that anchor. `writeLabel`
  adds `transform="rotate(a,x,y)"` in both modes. CIM export writes `DiagramObject.rotation` on a turned label's
  `TextDiagramObject`, and the import reads it. `XSLD_FORMAT.md` §4.6. Test: `TestExtract_RotatedLabel`.

- 2026-10-28: `parseTwoPortDevice` sets `Mirror` for lopsided shapes (`drawnMirrored`, `mirrorSides`: 29, 33, 37) from
  the side of the axis their drawing leans to, in the symbol's unrotated frame. `parseVAlign` reads `text-before-edge`
  (xsde2svg's) as `top`, and `writeLabel`/`writeDigitalDevice` write `top` as `text-before-edge` (was `hanging`, still
  read). Test: `TestExtract_MirroredArresterAndHangingName`.

- 2026-10-28: Per-diagram switching-state colors. `Diagram.StateColors` (`<stateColors><state state="0" color="red"/>…`,
  `DiagramStateColor`) replaces the caller's legend color for each state it lists, in `Render` and `RenderFragments`
  (`diagramStateLegend`); states it lacks still come from the legend. `SeedStateColors(d, legend)` copies the legend
  into a diagram that has none. Test: `TestRender_DiagramStateColorsOverrideLegend`.

- 2026-10-30: Live-state legends for two indicators, for rdss-dms. A FaultPassageIndicator template can use
  `{fpiStrokeAttr}` (` data-stroke-style="0:c0/,1:c1/,…"`, its ring's stroke per state) and `{fpiFillAttr}`
  (` data-fill="…"`, its text) built from the FPI legend (`stateColorSet.strokeStyleAttr`), so rdss-dms recolors it from
  a status point instead of showing the color fixed at save. A PowerflowIndicator's `<text>` carries
  `data-text="0:→,1:←"` (`powerflowTextLegend`, `powerflowGlyph`'s mapping), so rdss-dms turns the arrow live. The
  `data-fill` legend is now attribute-escaped. Test: `TestRender_IndicatorLiveStateLegends`. `XSLD_FORMAT.md` element
  table.
- 2026-12-03: `BuildPSCAD`: a PSCAD case as a diagram (layout, equipment, connections, electrical values, all source
  parameters) with a completeness report.
- 2026-12-03: PSCAD import: `AnalysePSCAD`, import answers (unknown components placed, source symbols, bus voltages,
  following line names with an `import-decision` record, scale, notes), flattening of modules with equipment, and open
  ends in the report.
- 2026-12-03: PSCAD import: the possible R-R//L source type and a flattened module's connection assumption are logged;
  every assumption of the format notes has a test.
- 2026-12-19: FPI data-stroke-style lists plain state colors, without the trailing "/".
- 2026-12-29: CIM class table refuses import rows that swap series and shunt equipment (sld-editor).
- 2026-12-29: CheckSeriesReactors: series reactors with one side leading only to ground (sld-editor).
