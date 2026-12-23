package components

import (
	"strings"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
	"reak/base/pkg/ui"
)

func JS() Node {
	return Group{
		cdnScript(
			"https://unpkg.com/htmx.org@2.0.11/dist/htmx.min.js",
			"sha384-2OatzQy1H+Zd/IIrjr1TcuDGqLXeHhbooAyJY1KdQMKnr4LZ22k31GBLdYKHmVjg",
		),
		cdnScript(
			"https://unpkg.com/alpinejs@3.17.6/dist/cdn.min.js",
			"sha384-xIMl+lkjsDN8G/RIDBscY4bn6EwDgUiYfxXAt02gtaARqjJCvekwd9j1fMnY6n5x",
		),
	}
}

// cdnScript loads a script from a CDN, which the browser will refuse to execute if the content does not match the hash.
// Always use an exact version, and update the hash whenever the version changes:
// curl -s <url> | openssl dgst -sha384 -binary | base64
func cdnScript(url, integrity string) Node {
	return Script(Src(url), Integrity(integrity), CrossOrigin("anonymous"), Defer())
}

func CSS() Node {
	return Link(
		Href(ui.StaticFile("main.css")),
		Rel("stylesheet"),
		Type("text/css"),
	)
}

func Metatags(r *ui.Request) Node {
	return Group{
		Meta(Charset("utf-8")),
		Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),
		Link(Rel("icon"), Href(ui.StaticFile("favicon.png"))),
		TitleEl(Text(r.Config.App.Name), If(r.Title != "", Text(" | "+r.Title))),
		If(r.Metatags.Description != "", Meta(Name("description"), Content(r.Metatags.Description))),
		If(len(r.Metatags.Keywords) > 0, Meta(Name("keywords"), Content(strings.Join(r.Metatags.Keywords, ", ")))),
	}
}
