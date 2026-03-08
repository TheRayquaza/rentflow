package registry

import (
	"fmt"

	"rentflow/backend/internal/plugins"
)

// Registry holds all registered scraper plugins.
type Registry struct {
	plugins map[string]plugins.Plugin
}

func New() *Registry {
	return &Registry{plugins: make(map[string]plugins.Plugin)}
}

func (r *Registry) Register(p plugins.Plugin) {
	r.plugins[p.Name()] = p
}

func (r *Registry) Get(name string) (plugins.Plugin, error) {
	p, ok := r.plugins[name]
	if !ok {
		return nil, fmt.Errorf("plugin %q not found", name)
	}
	return p, nil
}

func (r *Registry) All() []plugins.Plugin {
	result := make([]plugins.Plugin, 0, len(r.plugins))
	for _, p := range r.plugins {
		result = append(result, p)
	}
	return result
}

func (r *Registry) Infos() []plugins.Info {
	infos := make([]plugins.Info, 0, len(r.plugins))
	for _, p := range r.plugins {
		infos = append(infos, plugins.Info{
			Name:        p.Name(),
			Description: p.Description(),
		})
	}
	return infos
}
