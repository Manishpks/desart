package registry

import "context"

type Provider interface {
	Name() string
	Snapshot(ctx context.Context) (any, error)
	Restore(ctx context.Context, config any) error
	Validate(ctx context.Context, config any) error
}

type Registry struct {
	providers map[string]Provider
}

func NewRegistry() *Registry {
	return &Registry{
		providers: make(map[string]Provider),
	}
}

func (r *Registry) Register(p Provider) {
	r.providers[p.Name()] = p
}

func (r *Registry) Get(name string) Provider {
	return r.providers[name]
}

func (r *Registry) All() map[string]Provider {
	return r.providers
}

func (r *Registry) GetNames() []string {
	names := make([]string, 0, len(r.providers))
	for name := range r.providers {
		names = append(names, name)
	}
	return names
}
