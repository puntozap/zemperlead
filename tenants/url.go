package tenants

import "go.laravel.com/web"

// CompanyURL is a company's address: this site's host with the slug in front.
func CompanyURL(r *web.Request, slug string) string {
	scheme := "http"
	if r.IsSecure() {
		scheme = "https"
	}

	return scheme + "://" + slug + "." + r.Host
}
