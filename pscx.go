// The API of internal/pscx (PSCAD case import), re-exported; see it for documentation.

package slddoc

import (
	"io"

	"github.com/PVKonovalov/slddoc/internal/pscx"
)

type (
	PSCADCase           = pscx.Case
	PSCADComponent      = pscx.Component
	PSCADComponentPorts = pscx.ComponentPorts
	PSCADLine           = pscx.Line
	PSCADNameConflict   = pscx.NameConflict
	PSCADPortTable      = pscx.PortTable
	PSCADTopology       = pscx.Topology
)

var ErrPSCADNoMain = pscx.ErrNoMain

func ParsePSCAD(r io.Reader) (*PSCADCase, error) { return pscx.Parse(r) }

func ConnectPSCAD(c *PSCADCase, table PSCADPortTable) (*PSCADTopology, error) {
	return pscx.Connect(c, table)
}
