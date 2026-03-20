package tool

import "fmt"

// Registry manages registered infrastructure tools and provides lookup and detection.
type Registry struct {
	tools map[ToolName]Tool
	order []ToolName
}

// NewRegistry creates an empty Registry.
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[ToolName]Tool),
	}
}

// Register returns a new Registry with the given tool added.
// It does not mutate the original registry.
func (r *Registry) Register(t Tool) *Registry {
	newTools := make(map[ToolName]Tool, len(r.tools)+1)
	for k, v := range r.tools {
		newTools[k] = v
	}
	newTools[t.Name()] = t

	newOrder := make([]ToolName, len(r.order))
	copy(newOrder, r.order)
	if _, exists := r.tools[t.Name()]; !exists {
		newOrder = append(newOrder, t.Name())
	}

	return &Registry{tools: newTools, order: newOrder}
}

// Get returns the tool with the given name, or an error if not found.
func (r *Registry) Get(name ToolName) (Tool, error) {
	t, ok := r.tools[name]
	if !ok {
		return nil, fmt.Errorf("tool %q not registered", name)
	}
	return t, nil
}

// Detect iterates registered tools and returns the first one that detects
// a project in the given directory. Returns an error if no tool matches.
func (r *Registry) Detect(dir string) (Tool, error) {
	for _, name := range r.order {
		t := r.tools[name]
		if t.DetectProject(dir) {
			return t, nil
		}
	}
	return nil, fmt.Errorf("no registered tool detected a project in %q", dir)
}

// All returns all registered tools in registration order.
func (r *Registry) All() []Tool {
	result := make([]Tool, 0, len(r.order))
	for _, name := range r.order {
		result = append(result, r.tools[name])
	}
	return result
}
