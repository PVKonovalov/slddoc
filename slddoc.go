// The API of the internal packages, re-exported; see each for documentation.

package slddoc

import (
	"io"

	"github.com/PVKonovalov/slddoc/internal/cim"
	"github.com/PVKonovalov/slddoc/internal/designate"
	"github.com/PVKonovalov/slddoc/internal/extract"
	"github.com/PVKonovalov/slddoc/internal/model"
	"github.com/PVKonovalov/slddoc/internal/render"
	"github.com/PVKonovalov/slddoc/internal/repair"
	"github.com/PVKonovalov/slddoc/internal/seriesreactor"
	"github.com/PVKonovalov/slddoc/internal/windingorder"
)

// From internal/cim.

type (
	CIMClassTable             = cim.CIMClassTable
	CIMExport                 = cim.CIMExport
	CIMHeader                 = cim.CIMHeader
	CIMImportOptions          = cim.CIMImportOptions
	CIMLayoutKind             = cim.CIMLayoutKind
	CIMOptions                = cim.CIMOptions
	CIMPage                   = cim.CIMPage
	CIMSameVoltageTransformer = cim.CIMSameVoltageTransformer
	CIMWarning                = cim.CIMWarning
	CIMWindingVoltage         = cim.CIMWindingVoltage
)

const (
	CIMAuthoritySet    = cim.CIMAuthoritySet
	CIMLayoutForeign   = cim.CIMLayoutForeign
	CIMLayoutGenerated = cim.CIMLayoutGenerated
	CIMLayoutOwn       = cim.CIMLayoutOwn
	LinkToObjectCode   = cim.LinkToObjectCode
)

var (
	ErrNoDiagramLayout = cim.ErrNoDiagramLayout
)

func CIMHeaders(docs [][]byte) []CIMHeader { return cim.CIMHeaders(docs) }

func CIMLayoutHeader(headers []CIMHeader) (CIMHeader, bool) { return cim.CIMLayoutHeader(headers) }

func CIMSameVoltageTransformers(docs [][]byte) ([]CIMSameVoltageTransformer, error) {
	return cim.CIMSameVoltageTransformers(docs)
}

func ExportCIM(d *Diagram, opt CIMOptions) *CIMExport { return cim.ExportCIM(d, opt) }

func ImportCIM(docs [][]byte, opt CIMImportOptions) ([]CIMPage, error) {
	return cim.ImportCIM(docs, opt)
}

func NewCIMClassTable(shapes map[string]Class, export map[string][]string, draw map[string]string) (CIMClassTable, []string, error) {
	return cim.NewCIMClassTable(shapes, export, draw)
}

func ParseVoltage(name string) (float64, bool) { return cim.ParseVoltage(name) }

// From internal/designate.

type (
	DesignateOptions = designate.Options
	DesignationPlan  = designate.Plan
	DesignationRow   = designate.Row
	Hierarchy        = designate.Hierarchy
	Assignment       = designate.Assignment
	Difference       = designate.Difference
	LevelMember      = designate.LevelMember
	UnitCode         = designate.UnitCode
	VoltageCode      = designate.VoltageCode
)

// DefaultEndClasses are the element classes a connection exists for (lines always are).
var DefaultEndClasses = designate.DefaultEndClasses

// BuildHierarchy proposes d's functional hierarchy from its topology; it never names or renames anything.
func BuildHierarchy(d *Diagram, opt DesignateOptions) Hierarchy {
	return designate.BuildHierarchy(d, opt)
}

func Designate(d *Diagram, opt DesignateOptions) DesignationPlan { return designate.Designate(d, opt) }

// From internal/extract.

type (
	Report = extract.Report
)

func Extract(raw []byte, source string, voltageHints map[string]string) (*Diagram, Report, error) {
	return extract.Extract(raw, source, voltageHints)
}

func ObjectTypeName(code string) string { return extract.ObjectTypeName(code) }

// From internal/model.

type (
	Binding            = model.Binding
	BindingKind        = model.BindingKind
	BindingStatus      = model.BindingStatus
	DeletedBinding     = model.DeletedBinding
	DuplicateGroup     = model.DuplicateGroup
	DuplicateItem      = model.DuplicateItem
	HeldMRID           = model.HeldMRID
	NameItem           = model.NameItem
	WindingOrderReport = windingorder.Report
	WindingOrderIssue  = windingorder.Issue
	WindingVoltage     = windingorder.WindingVoltage
	NameConflict       = model.NameConflict
	MixedName          = model.MixedName
	NameReport         = model.NameReport
	NameOptions        = model.NameOptions
	NameMismatch       = model.NameMismatch
	MRIDChange         = model.MRIDChange
	MRIDGroup          = model.MRIDGroup
	MRIDItem           = model.MRIDItem
	Class              = model.Class
	Connector          = model.Connector
	ConnectorKind      = model.ConnectorKind
	ConnectorLineStyle = model.ConnectorLineStyle
	Diagram            = model.Diagram
	DiagramStateColor  = model.DiagramStateColor
	DigitalDevice      = model.DigitalDevice
	BarInstrument      = model.BarInstrument
	BarColors          = model.BarColors
	BarDefaults        = render.BarDefaults
	EditorSettings     = model.EditorSettings
	TracingImage       = model.TracingImage
	Electrical         = model.Electrical
	Element            = model.Element
	LineHalo           = model.LineHalo
	LineHalos          = model.LineHalos
	Label              = model.Label
	Layer              = model.Layer
	NeutralGrounding   = model.NeutralGrounding
	Node               = model.Node
	Point              = model.Point
	Port               = model.Port
	Revision           = model.Revision
	SourceParams       = model.SourceParams
	ParamSet           = model.ParamSet
	SourceParam        = model.SourceParam
	SourceText         = model.SourceText
	SchemeRef          = model.SchemeRef
	SubstationSector   = model.SubstationSector
	TableCell          = model.TableCell
	TerminalDirection  = model.TerminalDirection
	ConverterSides     = model.ConverterSides
	TransformerWinding = model.TransformerWinding
	VoltageClass       = model.VoltageClass
	WindingScheme      = model.WindingScheme
	Function           = model.Function
	FunctionKind       = model.FunctionKind
)

const (
	DesignationFull        = model.DesignationFull
	DesignationShort       = model.DesignationShort
	FunctionVoltageLevel   = model.FunctionVoltageLevel
	FunctionIncomingFeeder = model.FunctionIncomingFeeder
	FunctionOutgoingFeeder = model.FunctionOutgoingFeeder
	FunctionGenerator      = model.FunctionGenerator
	FunctionTransformer    = model.FunctionTransformer
	FunctionBusCoupler     = model.FunctionBusCoupler
	FunctionBusbar         = model.FunctionBusbar
	FunctionMeasuring      = model.FunctionMeasuring
	FunctionOther          = model.FunctionOther
)

var FunctionKinds = model.FunctionKinds

func FunctionDesignation(fs []Function, id int) string { return model.FunctionDesignation(fs, id) }

func ProductPart(name string) string { return model.ProductPart(name) }

const (
	BaseLayer                   = model.BaseLayer
	BarInstrumentShape          = model.BarInstrumentShape
	BarHorizontal               = model.BarHorizontal
	BarVertical                 = model.BarVertical
	BindingEquipment            = model.BindingEquipment
	BindingJump                 = model.BindingJump
	BindingMeas1                = model.BindingMeas1
	BindingMeas2                = model.BindingMeas2
	BindingSetpointLA           = model.BindingSetpointLA
	BindingSetpointLW           = model.BindingSetpointLW
	BindingSetpointHW           = model.BindingSetpointHW
	BindingSetpointHA           = model.BindingSetpointHA
	BindingNew                  = model.BindingNew
	BindingEdited               = model.BindingEdited
	ClassAnchorPole             = model.ClassAnchorPole
	ClassDevice                 = model.ClassDevice
	ClassZoneDivision           = model.ClassZoneDivision
	ClassArc                    = model.ClassArc
	ClassArrow                  = model.ClassArrow
	ClassAutomationDevice       = model.ClassAutomationDevice
	ClassDisplayPanel           = model.ClassDisplayPanel
	ClassBlockingFilter         = model.ClassBlockingFilter
	ClassBooster                = model.ClassBooster
	ClassBreaker                = model.ClassBreaker
	ClassBusBarSection          = model.ClassBusBarSection
	ClassButton                 = model.ClassButton
	ClassCableConnector         = model.ClassCableConnector
	ClassCableJoint             = model.ClassCableJoint
	ClassCapacitor              = model.ClassCapacitor
	ClassCapacitorBank          = model.ClassCapacitorBank
	ClassChassis                = model.ClassChassis
	ClassChokeCoil              = model.ClassChokeCoil
	ClassCircle                 = model.ClassCircle
	ClassConnectorArrow         = model.ClassConnectorArrow
	ClassConnectorPoint         = model.ClassConnectorPoint
	ClassContainer              = model.ClassContainer
	ClassCurrentTransformer     = model.ClassCurrentTransformer
	ClassDisconnector           = model.ClassDisconnector
	ClassDisconnectorFuse       = model.ClassDisconnectorFuse
	ClassEnclosedSubstation     = model.ClassEnclosedSubstation
	ClassFaultPassageIndicator  = model.ClassFaultPassageIndicator
	ClassFork                   = model.ClassFork
	ClassFuse                   = model.ClassFuse
	ClassGenerator              = model.ClassGenerator
	ClassGround                 = model.ClassGround
	ClassGroundSwitch           = model.ClassGroundSwitch
	ClassHalfChassis            = model.ClassHalfChassis
	ClassJunctionPoint          = model.ClassJunctionPoint
	ClassKnifeSwitch            = model.ClassKnifeSwitch
	ClassKnifeSwitch3           = model.ClassKnifeSwitch3
	ClassLED                    = model.ClassLED
	ClassLamp                   = model.ClassLamp
	ClassLampOnPole             = model.ClassLampOnPole
	ClassLine                   = model.ClassLine
	ClassLoad                   = model.ClassLoad
	ClassLoadBreakSwitch        = model.ClassLoadBreakSwitch
	ClassNetworkInfeed          = model.ClassNetworkInfeed
	ClassNonIntersection        = model.ClassNonIntersection
	ClassPackageSubstation      = model.ClassPackageSubstation
	ClassPicture                = model.ClassPicture
	ClassPolygon                = model.ClassPolygon
	ClassPostPole               = model.ClassPostPole
	ClassPowerCircuitBreaker    = model.ClassPowerCircuitBreaker
	ClassPowerPlant             = model.ClassPowerPlant
	ClassPowerPole              = model.ClassPowerPole
	ClassPowerTransformer       = model.ClassPowerTransformer
	ClassPowerflowIndicator     = model.ClassPowerflowIndicator
	ClassReactor                = model.ClassReactor
	ClassReactorShunt           = model.ClassReactorShunt
	ClassRectangle              = model.ClassRectangle
	ClassResistor               = model.ClassResistor
	ClassRoad                   = model.ClassRoad
	ClassSectionalizer          = model.ClassSectionalizer
	ClassShortCircuiter         = model.ClassShortCircuiter
	ClassShortCircuiterNoGround = model.ClassShortCircuiterNoGround
	ClassSmallWindow            = model.ClassSmallWindow
	ClassStarter                = model.ClassStarter
	ClassStaticVarCompensator   = model.ClassStaticVarCompensator
	ClassSubstation             = model.ClassSubstation
	ClassSurgeArrester          = model.ClassSurgeArrester
	ClassSynchronousCompensator = model.ClassSynchronousCompensator
	ClassSynchronousMotor       = model.ClassSynchronousMotor
	ClassTwoTerminalBox         = model.ClassTwoTerminalBox
	ClassAcDcConverter          = model.ClassAcDcConverter
	SidesAcAc                   = model.SidesAcAc
	SidesDcAc                   = model.SidesDcAc
	SidesAcDc                   = model.SidesAcDc
	ClassTable                  = model.ClassTable
	ClassTable2                 = model.ClassTable2
	ClassThyristor              = model.ClassThyristor
	ClassVoltageTransformer     = model.ClassVoltageTransformer
	ClassWindowIcon             = model.ClassWindowIcon
	GroundingIsolated           = model.GroundingIsolated
	GroundingResistor           = model.GroundingResistor
	GroundingSolid              = model.GroundingSolid
	KindBusWork                 = model.KindBusWork
	KindBusbarWire              = model.KindBusbarWire
	KindCableLine               = model.KindCableLine
	KindLinkToObject            = model.KindLinkToObject
	KindOverheadLine            = model.KindOverheadLine
	LineStyleDashDot            = model.LineStyleDashDot
	LineStyleDashed             = model.LineStyleDashed
	LineStyleDotted             = model.LineStyleDotted
	LineStyleSolid              = model.LineStyleSolid
	SchemeDelta                 = model.SchemeDelta
	SchemeWye                   = model.SchemeWye
	SchemeWyeN                  = model.SchemeWyeN
	TerminalBottom              = model.TerminalBottom
	TerminalLeft                = model.TerminalLeft
	TerminalRight               = model.TerminalRight
	TerminalTop                 = model.TerminalTop
)

func Load(r io.Reader) (*Diagram, error) { return model.Load(r) }

func ValidateBindings(d *Diagram) error { return model.ValidateBindings(d) }

// IsSetpointKind tells whether k is a bar instrument's setpoint binding kind.
func IsSetpointKind(k BindingKind) bool { return model.IsSetpointKind(k) }

// ValidateBarInstrument checks one bar instrument's values; see the model.
func ValidateBarInstrument(b BarInstrument) error { return model.ValidateBarInstrument(b) }

// ValidateBarInstruments returns one warning per invalid bar instrument of d; nothing is changed.
func ValidateBarInstruments(d *Diagram) []string { return model.ValidateBarInstruments(d) }

// NormalizeConverterSides sets an AC/DC converter's unknown sides (DC/DC) to AC/AC and returns one warning for each.
func NormalizeConverterSides(d *Diagram) []string { return model.NormalizeConverterSides(d) }

// ReadScheme reads only the <scheme> of the .xsld in r (nil when it has none), without parsing the whole diagram.
func ReadScheme(r io.Reader) (*SchemeRef, error) { return model.ReadScheme(r) }

func LoadVoltageHints(r io.Reader) (map[string]string, error) { return model.LoadVoltageHints(r) }

func ScaledTerminal(t Point, step int) Point { return model.ScaledTerminal(t, step) }

func SizeFactor(step int) float64 { return model.SizeFactor(step) }

func UsesSizeStep(c Class) bool { return model.UsesSizeStep(c) }

// From internal/render.

type (
	RenderMode    = render.RenderMode
	StateColor    = render.StateColor
	SymbolLibrary = render.SymbolLibrary
)

const (
	Interactive = render.Interactive
	Static      = render.Static
)

func HasLeads(shape string) bool { return render.HasLeads(shape) }

func LeadTerminal(e Element, t Point) Point { return render.LeadTerminal(e, t) }

func LoadSymbolLibrary(r io.Reader) (*SymbolLibrary, error) { return render.LoadSymbolLibrary(r) }

func NewSymbolLibrary(templates map[string]string) *SymbolLibrary {
	return render.NewSymbolLibrary(templates)
}

func Render(d *Diagram, lib *SymbolLibrary, w io.Writer, mode RenderMode, defaultFPIText string, fpiStateColorLegend []StateColor, stateColorLegend ...StateColor) error {
	return render.Render(d, lib, w, mode, defaultFPIText, fpiStateColorLegend, stateColorLegend...)
}

func RenderFragments(d *Diagram, lib *SymbolLibrary, ids []int, mode RenderMode, defaultFPIText string, fpiStateColorLegend []StateColor, stateColorLegend ...StateColor) (map[int]string, error) {
	return render.RenderFragments(d, lib, ids, mode, defaultFPIText, fpiStateColorLegend, stateColorLegend...)
}

func SeedStateColors(d *Diagram, legend []StateColor) { render.SeedStateColors(d, legend) }

// From internal/repair.

var (
	SizeSteps = repair.SizeSteps
)

// DropDefaultHaloColors removes from e's HaloColors the colors equal to their halos' color in halos.
func DropDefaultHaloColors(e *Element, halos LineHalos) { model.DropDefaultHaloColors(e, halos) }

func EnsureIDs(d *Diagram) bool { return repair.EnsureIDs(d) }

// EnsureMRIDs gives every equipment item, winding and equipment connector without an mRID a new UUID v7, and a new
// one to every holder of an mRID but the one with the lowest id; it reports whether anything changed.
func EnsureMRIDs(d *Diagram) bool { return model.EnsureMRIDs(d) }

// DuplicateMRIDs lists the mRIDs several items hold; call it before EnsureMRIDs, then FillNewMRIDs after it.
func DuplicateMRIDs(d *Diagram) []MRIDGroup { return model.DuplicateMRIDs(d) }

// HeldMRIDs lists the mRIDs the equipment of d holds, each with its holder.
func HeldMRIDs(d *Diagram) []HeldMRID { return model.HeldMRIDs(d) }

// MissingMRIDs lists the equipment items, windings and equipment connectors without an mRID.
func MissingMRIDs(d *Diagram) []MRIDItem { return model.MissingMRIDs(d) }

func FillNewMRIDs(d *Diagram, groups []MRIDGroup) { model.FillNewMRIDs(d, groups) }

// RenewMRIDs gives every equipment item of a diagram copied to a new one a new mRID and drops its CIM identities.
func RenewMRIDs(d *Diagram) { model.RenewMRIDs(d) }

// NoteMRIDs is the Revision.Note of the revision written when opening a diagram assigned mRIDs.
const NoteMRIDs = model.NoteMRIDs

// NewMRID returns a new identity, a lower-case UUID v7.
func NewMRID() string { return model.NewMRID() }

func InferSizeSteps(d *Diagram, terminals map[string][]Point) bool {
	return repair.InferSizeSteps(d, terminals)
}

func MostUsedVoltage(d *Diagram) int { return repair.MostUsedVoltage(d) }

func Repair(d *Diagram, terminals map[string][]Point) bool { return repair.Repair(d, terminals) }

// From internal/model: values of Electrical.SourceMode.
const (
	SourceAtTerminal      = model.SourceAtTerminal
	SourceBehindImpedance = model.SourceBehindImpedance
)

// CheckNames lists the equipment names that are not unique in their scope (bay, no bay, lines), the empty names and
// the names mixing Latin and Cyrillic letters; the elements whose shape code is in opt.Skip are not checked, and opt.Global compares each class across the whole diagram; see model.CheckNames.
func CheckNames(d *Diagram, opt NameOptions) NameReport { return model.CheckNames(d, opt) }

// NameKey is what two names are compared by (trimmed, case-folded, Cyrillic lookalikes mapped to Latin).
func NameKey(name string) string { return model.NameKey(name) }

// LookalikeTable is the Cyrillic → Latin letter table NameKey uses.
func LookalikeTable() map[rune]rune { return model.LookalikeTable() }

// ToLatin and ToCyrillic rewrite a name in one alphabet; ok is false when a letter has no lookalike.
func ToLatin(name string) (string, bool)    { return model.ToLatin(name) }
func ToCyrillic(name string) (string, bool) { return model.ToCyrillic(name) }

// CheckWindingOrder lists the transformers whose windings are not in descending voltage (end 1 the highest) and those
// whose voltages are not all known; see windingorder.Check.
func CheckWindingOrder(d *Diagram) WindingOrderReport { return windingorder.Check(d) }

// CheckSeriesReactors returns the ids of the series reactors with one side leading only to ground, see
// seriesreactor.Check.
func CheckSeriesReactors(d *Diagram) []int { return seriesreactor.Check(d) }

// ReorderWindings puts the windings of the transformers in ids (empty: all misordered ones) in descending voltage,
// moving only data (each winding keeps its drawing Slot) and returns the number changed; see windingorder.Reorder.
func ReorderWindings(d *Diagram, ids []int) int { return windingorder.Reorder(d, ids) }

// DesignationMatches tells whether a designated name starts with its connection's designation.
func DesignationMatches(name, designation string) bool {
	return model.DesignationMatches(name, designation)
}
