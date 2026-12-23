package forms

import (
	"net/http"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
	"reak/base/ent/admin"
	"reak/base/pkg/routenames"
	"reak/base/pkg/ui"
	. "reak/base/pkg/ui/components"
)

func AdminEntityDelete(r *ui.Request, entityType admin.EntityType) Node {
	return Form(
		Method(http.MethodPost),
		P(
			Textf("Are you sure you want to delete this %s?", entityType.GetName()),
		),
		ControlGroup(
			FormButton(ColorError, "Delete"),
			ButtonLink(
				ColorNone,
				r.Path(routenames.AdminEntityList(entityType.GetName())),
				"Cancel",
			),
		),
		CSRF(r),
	)
}
