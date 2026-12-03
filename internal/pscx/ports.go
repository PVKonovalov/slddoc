package pscx

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ComponentPorts is what a library component connects with, at orient 0 in PSCAD units. A component without ports
// (a note) is known and connects to nothing.
type ComponentPorts struct {
	Ports map[string][]int `yaml:"ports"`
	// Signals are control ports: wires reaching them carry no electricity.
	Signals map[string][]int `yaml:"signals"`
	// PassThrough joins the component's two ports into one node (a meter in series).
	PassThrough bool `yaml:"passThrough"`
	// Ground makes the node at the component's port grounded.
	Ground bool `yaml:"ground"`
}

// PortTable maps a "lib:name" definition to its ports.
type PortTable map[string]ComponentPorts

// Validate reports the first entry that cannot be used.
func (t PortTable) Validate() error {
	for _, defn := range slices.Sorted(maps.Keys(t)) {
		c := t[defn]
		if lib, name, ok := strings.Cut(defn, ":"); !ok || lib == "" || name == "" {
			return fmt.Errorf("pscx ports: %q is not a \"library:name\" definition", defn)
		}
		for _, set := range []map[string][]int{c.Ports, c.Signals} {
			for name, at := range set {
				if name == "" || len(at) != 2 {
					return fmt.Errorf("pscx ports: %s port %q needs a name and [x, y]", defn, name)
				}
			}
		}
		for name := range c.Signals {
			if _, ok := c.Ports[name]; ok {
				return fmt.Errorf("pscx ports: %s port %q is both electrical and a signal", defn, name)
			}
		}
		if c.PassThrough && len(c.Ports) != 2 {
			return fmt.Errorf("pscx ports: %s is passThrough and needs exactly 2 ports", defn)
		}
		if c.Ground && len(c.Ports) != 1 {
			return fmt.Errorf("pscx ports: %s is ground and needs exactly 1 port", defn)
		}
	}
	return nil
}

// Orient turns a port offset by a component's orient 0..7: orient%4 quarter turns clockwise on screen, after a mirror
// x -> -x when orient is 4 or more.
func Orient(p Point, orient int) Point {
	if orient >= 4 {
		p.X = -p.X
	}
	for range orient % 4 {
		p.X, p.Y = -p.Y, p.X
	}
	return p
}
