package compiler

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type RojoProject struct {
	Name string         `json:"name"`
	Tree map[string]any `json:"tree"`

	Paths map[string]string `json:"-"`
}

func LoadRojoProject(projectFile string) (*RojoProject, error) {
	data, err := os.ReadFile(projectFile)
	if err != nil {
		return nil, err
	}
	var proj RojoProject
	if err := json.Unmarshal(data, &proj); err != nil {
		return nil, fmt.Errorf("parse %s: %w", projectFile, err)
	}
	proj.Paths = make(map[string]string)
	if proj.Tree != nil {
		walkRojoNode(proj.Tree, nil, proj.Paths)
	}
	return &proj, nil
}

func walkRojoNode(node map[string]any, chain []string, out map[string]string) {
	if rawPath, ok := node["$path"].(string); ok && rawPath != "" {
		luauExpr := buildRojoLuauExpr(chain)
		if luauExpr != "" {
			norm := filepath.ToSlash(filepath.Clean(rawPath))
			out[norm] = luauExpr

			base := strings.ToLower(filepath.Base(norm))
			if _, exists := out[base]; !exists {
				out[base] = luauExpr
			}
		}
	}
	for k, v := range node {
		if strings.HasPrefix(k, "$") {
			continue
		}
		if child, ok := v.(map[string]any); ok {
			walkRojoNode(child, append(chain, k), out)
		}
	}
}

func buildRojoLuauExpr(chain []string) string {
	if len(chain) == 0 {
		return "game"
	}
	expr := fmt.Sprintf(`game:GetService(%q)`, chain[0])
	for _, seg := range chain[1:] {
		expr += fmt.Sprintf(`:WaitForChild(%q)`, seg)
	}
	return expr
}

func (p *RojoProject) ResolveImport(importPath string) (string, bool) {
	if p == nil || len(p.Paths) == 0 {
		return "", false
	}
	parts := strings.Split(strings.Trim(importPath, "/"), "/")
	if len(parts) == 0 {
		return "", false
	}

	last := strings.ToLower(parts[len(parts)-1])
	if expr, ok := p.Paths[last]; ok {
		return expr, true
	}

	if len(parts) >= 2 {
		parent := strings.ToLower(parts[len(parts)-2])
		if expr, ok := p.Paths[parent]; ok {
			return fmt.Sprintf(`%s:WaitForChild(%q)`, expr, parts[len(parts)-1]), true
		}
	}
	return "", false
}
