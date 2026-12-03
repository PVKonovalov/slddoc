package model

// SourceParams is the complete parameter data an item was imported from, kept verbatim so that nothing is lost where
// the model has no field for it. It never affects rendering or topology.
type SourceParams struct {
	// Source names the tool the data came from, "pscad".
	Source string     `xml:"source,attr" json:"source"`
	Sets   []ParamSet `xml:"set" json:"sets"`
}

// ParamSet is the parameters of one source component. Role says what it is to the item: "item", "wrapper", "row",
// "attached", ...
type ParamSet struct {
	Role   string        `xml:"role,attr" json:"role"`
	Defn   string        `xml:"defn,attr,omitempty" json:"defn,omitempty"`
	Params []SourceParam `xml:"param" json:"params,omitempty"`
	Texts  []SourceText  `xml:"text" json:"texts,omitempty"`
}

// SourceParam is one parameter with its value as written in the source, unit included.
type SourceParam struct {
	Name  string `xml:"name,attr" json:"name"`
	Value string `xml:"value,attr" json:"value"`
}

// SourceText is a named block of source text, such as a component's script.
type SourceText struct {
	Name string `xml:"name,attr" json:"name"`
	Text string `xml:",chardata" json:"text"`
}
