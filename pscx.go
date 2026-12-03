// The API of internal/pscx (PSCAD case import), re-exported; see it for documentation.

package slddoc

import (
	"io"

	"github.com/PVKonovalov/slddoc/internal/pscx"
)

type (
	PSCADAnalysis       = pscx.Analysis
	PSCADAnswers        = pscx.Answers
	PSCADCase           = pscx.Case
	PSCADComponent      = pscx.Component
	PSCADComponentPorts = pscx.ComponentPorts
	PSCADLine           = pscx.Line
	PSCADLogEntry       = pscx.LogEntry
	PSCADOpenEnd        = pscx.OpenEnd
	PSCADMapping        = pscx.Mapping
	PSCADOptions        = pscx.Options
	PSCADReport         = pscx.Report
	PSCADResult         = pscx.Result
	PSCADNameConflict   = pscx.NameConflict
	PSCADPortTable      = pscx.PortTable
	PSCADTopology       = pscx.Topology
)

var ErrPSCADNoMain = pscx.ErrNoMain

func ParsePSCAD(r io.Reader) (*PSCADCase, error) { return pscx.Parse(r) }

func ConnectPSCAD(c *PSCADCase, table PSCADPortTable) (*PSCADTopology, error) {
	return pscx.Connect(c, table)
}

// Equipment kinds of PSCADMapping.
const (
	PSCADTransformer = pscx.AsTransformer
	PSCADSource      = pscx.AsSource
	PSCADLoad        = pscx.AsLoad
	PSCADCapacitor   = pscx.AsCapacitor
	PSCADPlaced      = pscx.AsPlaced
)

func BuildPSCAD(c *PSCADCase, table PSCADPortTable, opt PSCADOptions) (*PSCADResult, error) {
	return pscx.Build(c, table, opt)
}

func AnalysePSCAD(c *PSCADCase, table PSCADPortTable, opt PSCADOptions) (*PSCADAnalysis, error) {
	return pscx.Analyse(c, table, opt)
}
