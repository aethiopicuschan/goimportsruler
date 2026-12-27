package config

type Rule struct {
	name        string
	description string
	sources     []Package
	disallow    []Package
	excludes    []Package
	allow       []Package
	replace     string
}

func (r *Rule) Name() string {
	return r.name
}

func (r *Rule) Description() string {
	return r.description
}

func (r *Rule) Sources() []Package {
	return r.sources
}

func (r *Rule) Disallow() []Package {
	return r.disallow
}

func (r *Rule) Excludes() []Package {
	return r.excludes
}

// Allow returns import path patterns that are permitted even if they match Disallow.
func (r *Rule) Allow() []Package {
	return r.allow
}

// Replace returns the package that should be used instead of the disallowed imports (optional).
func (r *Rule) Replace() string {
	return r.replace
}

func (r *Rule) toDTO() rule {
	sources := make([]pack, len(r.Sources()))
	for i, p := range r.Sources() {
		sources[i] = p.toDTO()
	}
	disallow := make([]pack, len(r.Disallow()))
	for i, p := range r.Disallow() {
		disallow[i] = p.toDTO()
	}
	excludes := make([]pack, len(r.Excludes()))
	for i, p := range r.Excludes() {
		excludes[i] = p.toDTO()
	}
	allow := make([]pack, len(r.Allow()))
	for i, p := range r.Allow() {
		allow[i] = p.toDTO()
	}
	return rule{
		Name:        r.Name(),
		Description: r.Description(),
		Sources:     sources,
		Disallow:    disallow,
		Excludes:    excludes,
		Allow:       allow,
		Replace:     r.Replace(),
	}
}

type rule struct {
	Name        string `json:"name"`               // rule name
	Description string `json:"description"`        // rule description
	Sources     []pack `json:"sources"`            // source packages
	Disallow    []pack `json:"disallow"`           // packages to disallow
	Excludes    []pack `json:"excludes,omitempty"` // source packages to exclude from this rule (optional)
	Allow       []pack `json:"allow,omitempty"`    // import packages to allow even if disallowed (optional)
	Replace     string `json:"replace,omitempty"`  // package to use instead of the disallowed imports (optional)
}

func (r *rule) toRule() Rule {
	sources := make([]Package, len(r.Sources))
	for i, p := range r.Sources {
		sources[i] = p.toPackage()
	}
	disallow := make([]Package, len(r.Disallow))
	for i, p := range r.Disallow {
		disallow[i] = p.toPackage()
	}
	excludes := make([]Package, len(r.Excludes))
	for i, p := range r.Excludes {
		excludes[i] = p.toPackage()
	}
	allow := make([]Package, len(r.Allow))
	for i, p := range r.Allow {
		allow[i] = p.toPackage()
	}
	return Rule{
		name:        r.Name,
		description: r.Description,
		sources:     sources,
		disallow:    disallow,
		excludes:    excludes,
		allow:       allow,
		replace:     r.Replace,
	}
}
