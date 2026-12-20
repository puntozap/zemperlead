package records

import (
	"strings"

	"go.laravel.com/web"

	"zemperlead/bread"
	"zemperlead/rbac"
)

// Summary answers the panel of a screen with the result of a period: what the
// BREAD's panel sets, over the rows the person is asking about.
func Summary(r *web.Request) *web.Response {
	spec, err := open(r, rbac.Browse)
	if err != nil {
		return web.Fail(err)
	}

	values := r.URL.Query()
	query := bread.SummaryQuery{
		From: strings.TrimSpace(values.Get("from")), To: strings.TrimSpace(values.Get("to")),
		Search: strings.TrimSpace(values.Get("q")), Filters: map[string]string{},
	}
	if len(query.Search) > 100 {
		query.Search = query.Search[:100]
	}
	for _, column := range spec.PanelOf().Filters {
		if value := values.Get("f_" + column); len(value) <= 100 {
			query.Filters[column] = value
		}
	}

	summary, invalid, err := spec.Summarize(r, query)
	if err != nil {
		return web.Fail(err)
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	return web.JSON(summary)
}
