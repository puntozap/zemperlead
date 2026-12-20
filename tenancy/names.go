package tenancy

import (
	"regexp"
	"strings"
)

var (
	slugPattern     = regexp.MustCompile(`^[a-z][a-z0-9-]{1,30}$`)
	databasePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,60}$`)
)

// ValidSlug reports whether slug can name a tenant and its subdomain.
func ValidSlug(slug string) bool {
	return slugPattern.MatchString(slug)
}

// reserved are subdomains a company may not take: they look like the
// application's own addresses or invite phishing.
var reserved = map[string]bool{
	"www": true, "admin": true, "api": true, "app": true, "mail": true, "smtp": true, "ftp": true,
	"static": true, "assets": true, "cdn": true, "dashboard": true, "login": true, "register": true,
	"auth": true, "support": true, "help": true, "status": true, "blog": true, "docs": true,
	"central": true, "root": true, "localhost": true,
}

// Reserved reports whether slug is a subdomain no company may take.
func Reserved(slug string) bool {
	return reserved[slug]
}

// DatabaseName returns the name of the database that holds a tenant's data.
func (m *Manager) DatabaseName(slug string) string {
	return m.prefix + strings.ReplaceAll(slug, "-", "_")
}

// legacyPrefix is the prefix tenant databases had before it became configurable
// by default as "tenant_"; those databases stay valid.
const legacyPrefix = "condominio_"

// ownsDatabase reports whether name is a tenant database this application may
// open or drop, never the central database or a server's system databases.
func (m *Manager) ownsDatabase(name string) bool {
	for _, prefix := range []string{m.prefix, legacyPrefix} {
		if strings.HasPrefix(name, prefix) && name != prefix && databasePattern.MatchString(name) {
			return true
		}
	}
	return false
}
