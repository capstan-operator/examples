package v1

import (
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/schema"
)

// StaticSite is a web site built from a Git repository and served by nginx.
type StaticSite struct {
	operator.Resource

	Spec   StaticSiteSpec   `json:"spec"`
	Status StaticSiteStatus `json:"status"`
}

func (s *StaticSite) DeepCopyObject() runtime.Object { return operator.Copy(s) }

// StaticSiteSpec is the desired state of a StaticSite.
type StaticSiteSpec struct {
	// Repository is the HTTPS URL of the Git repository to build.
	Repository string `json:"repository,omitempty"`
	// Ref is a branch, a tag or a commit.
	Ref string `json:"ref,omitempty"`
	// Host is the host name the site is served on.
	Host string `json:"host,omitempty"`
	// Replicas is the number of nginx pods.
	Replicas int32 `json:"replicas,omitempty"`
	// Poll is how often the ref is looked up again, such as 2m. Empty turns polling off.
	Poll string `json:"poll"`
	// Build tells how the site is built from the repository.
	Build Build `json:"build,omitzero"`
}

// Build is the recipe that turns a checkout into the folder nginx serves.
type Build struct {
	// Image is the container image the commands run in.
	Image string `json:"image,omitempty"`
	// Commands are run in order with sh -c in the root of the checkout.
	Commands []string `json:"commands,omitempty"`
	// Output is the folder the commands write the site to.
	Output string `json:"output,omitempty"`
}

// StaticSiteStatus is the observed state of a StaticSite.
type StaticSiteStatus struct {
	operator.Status
	// Revision is the first 12 characters of the commit being served.
	Revision string `json:"revision,omitempty"`
	// URL is the address of the site.
	URL string `json:"url,omitempty"`
}

func (s *StaticSiteSpec) Rules() schema.Rules {
	return schema.For(s,
		schema.Field(&s.Repository, schema.Required(), schema.Pattern(`^https://`)),
		schema.Field(&s.Ref, schema.Default("main")),
		schema.Field(&s.Host, schema.Required(), schema.Pattern(`^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$`)),
		schema.Field(&s.Replicas, schema.Min(1), schema.Max(10), schema.Default(2)),
		schema.Field(&s.Poll, schema.Pattern(`^(?:(?:[0-9]+(?:\.[0-9]+)?[hms])+)?$`), schema.Default("2m")),
		schema.CEL("self.poll == '' || duration(self.poll) >= duration('30s')", "poll must be at least 30s"),
	)
}

func (b *Build) Rules() schema.Rules {
	return schema.For(b,
		schema.Field(&b.Image, schema.Default("node:22-alpine")),
		schema.Field(&b.Commands, schema.Default([]string{"npm ci", "npm run build"})),
		schema.Field(&b.Output, schema.Default("dist")),
	)
}

func (*StaticSite) ShortNames() []string { return []string{"site"} }

func (*StaticSite) Columns() []operator.Column {
	return []operator.Column{
		{Name: "Host", JSONPath: ".spec.host"},
		{Name: "Revision", JSONPath: ".status.revision"},
		{Name: "URL", JSONPath: ".status.url"},
	}
}

func init() {
	operator.Register(GroupVersion, &StaticSite{})
}
