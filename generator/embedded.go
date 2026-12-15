package generator

import (
	"embed"
	"text/template"
)

//go:embed enum.tmpl enum_string.tmpl go-enum-shared.tmpl
var content embed.FS

func (g *Generator) addEmbeddedTemplates() {
	g.t = template.Must(g.t.ParseFS(content, "*.tmpl"))
}
