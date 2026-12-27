package config

type Rule struct {
	name        string
	description string
	sources     []Package
	disallow    []DisallowEntry
	excludes    []Package
	allow       []Package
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

// Disallow returns the disallowed import path patterns, each with an optional replacement.
func (r *Rule) Disallow() []DisallowEntry {
	return r.disallow
}

func (r *Rule) Excludes() []Package {
	return r.excludes
}

// Allow returns import path patterns that are permitted even if they match Disallow.
func (r *Rule) Allow() []Package {
	return r.allow
}

func (r *Rule) toDTO() rule {
	sources := make([]pack, len(r.Sources()))
	for i, p := range r.Sources() {
		sources[i] = p.toDTO()
	}
	disallow := make([]disallowEntry, len(r.Disallow()))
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
	}
}

type rule struct {
	Name        string          `json:"name"`               // rule name
	Description string          `json:"description"`        // rule description
	Sources     []pack          `json:"sources"`            // source packages
	Disallow    []disallowEntry `json:"disallow"`           // packages to disallow, optionally with a replacement
	Excludes    []pack          `json:"excludes,omitempty"` // source packages to exclude from this rule (optional)
	Allow       []pack          `json:"allow,omitempty"`    // import packages to allow even if disallowed (optional)
}

func (r *rule) toRule() Rule {
	sources := make([]Package, len(r.Sources))
	for i, p := range r.Sources {
		sources[i] = p.toPackage()
	}
	disallow := make([]DisallowEntry, len(r.Disallow))
	for i, d := range r.Disallow {
		disallow[i] = d.toDisallowEntry()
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
	}
}
