package physics

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// LoadWorld reads a world file and validates it.
func LoadWorld(path string) (*World, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var w World
	if err := json.Unmarshal(data, &w); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	if err := w.Validate(); err != nil {
		return nil, err
	}
	return &w, nil
}

// SaveWorld writes a world file as indented JSON.
func SaveWorld(path string, w *World) error {
	data, err := json.MarshalIndent(w, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Find returns the body with the given name (case-insensitive).
func (w *World) Find(name string) (*Body, error) {
	for i := range w.Bodies {
		if strings.EqualFold(w.Bodies[i].Name, name) {
			return &w.Bodies[i], nil
		}
	}
	return nil, fmt.Errorf("no body named %q", name)
}

// Validate checks the world is internally consistent.
func (w *World) Validate() error {
	roots := 0
	seen := map[string]bool{}
	for _, b := range w.Bodies {
		key := strings.ToLower(b.Name)
		if b.Name == "" {
			return fmt.Errorf("a body has no name")
		}
		if seen[key] {
			return fmt.Errorf("duplicate body %q", b.Name)
		}
		seen[key] = true
		if b.Mu <= 0 {
			return fmt.Errorf("%s: mu must be positive", b.Name)
		}
		if b.Radius <= 0 {
			return fmt.Errorf("%s: radius must be positive", b.Name)
		}
		if b.Parent == "" {
			roots++
		}
	}
	if roots != 1 {
		return fmt.Errorf("world needs exactly one root body (no parent), found %d", roots)
	}
	for _, b := range w.Bodies {
		if b.Parent == "" {
			continue
		}
		p, err := w.Find(b.Parent)
		if err != nil {
			return fmt.Errorf("%s: parent %q not found", b.Name, b.Parent)
		}
		if b.OrbitRadius <= p.Radius {
			return fmt.Errorf("%s: orbit radius is inside %s", b.Name, p.Name)
		}
	}
	return nil
}
