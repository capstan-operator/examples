// Package factory builds valid StaticSite objects for tests.
package factory

import v1 "static-site-operator/api/v1"

// StaticSite returns a valid StaticSite after applying the modifiers.
func StaticSite(modify ...func(*v1.StaticSite)) *v1.StaticSite {
	site := &v1.StaticSite{
		Name: "docs",
		Spec: v1.StaticSiteSpec{
			Repository: "https://example.com/acme/docs.git",
			Ref:        "main",
			Host:       "docs.example.com",
			Replicas:   2,
			Poll:       "2m",
			Build: v1.Build{
				Image:    "node:22-alpine",
				Commands: []string{"npm ci", "npm run build"},
				Output:   "dist",
			},
		},
	}

	for _, m := range modify {
		m(site)
	}

	return site
}
