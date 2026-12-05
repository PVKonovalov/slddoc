package extract

import (
	"bytes"
	"strings"
	"testing"

	"github.com/PVKonovalov/slddoc/internal/model"
	"github.com/PVKonovalov/slddoc/internal/render"
)

func TestTitle_RoundTrip(t *testing.T) {
	const title = `Схема "A" <1> & -- 2`
	d := &model.Diagram{Width: 100, Height: 100, Title: title}

	var xsld bytes.Buffer
	if err := d.Save(&xsld); err != nil {
		t.Fatal(err)
	}
	loaded, err := model.Load(&xsld)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Title != title {
		t.Errorf("xsld title = %q", loaded.Title)
	}

	var svg bytes.Buffer
	if err := render.Render(loaded, &render.SymbolLibrary{}, &svg, render.Static, "", nil); err != nil {
		t.Fatal(err)
	}
	back, _, err := Extract(svg.Bytes(), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if back.Title != title {
		t.Errorf("svg title = %q in\n%s", back.Title, svg.String())
	}

	var canvas bytes.Buffer
	if err := render.Render(loaded, &render.SymbolLibrary{}, &canvas, render.Interactive, "", nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(canvas.String(), "<title>") {
		t.Errorf("canvas render has a title:\n%s", canvas.String())
	}
}
