// Package template loads and renders the built-in AGENTS.md template.
package template

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/moods445/agent-init/templates"
)

// Placeholder is replaced with the project name when rendering.
const Placeholder = "{{PROJECT_NAME}}"

// LoadAGENTS returns the AGENTS.md template content.
//
// Resolution order:
//  1. explicit path (--template)
//  2. $XDG_CONFIG_HOME/agent-init/templates/AGENTS.md
//  3. built-in template
func LoadAGENTS(explicit string) (string, error) {
	if explicit != "" {
		b, err := os.ReadFile(explicit)
		if err != nil {
			return "", fmt.Errorf("read template %q: %w", explicit, err)
		}
		return string(b), nil
	}

	if path, ok := overridePath(); ok {
		b, err := os.ReadFile(path)
		switch {
		case err == nil:
			return string(b), nil
		case !os.IsNotExist(err):
			return "", fmt.Errorf("read template %q: %w", path, err)
		}
	}

	return templates.AgentsMD, nil
}

// Render substitutes the project name placeholder.
func Render(content, projectName string) string {
	return strings.ReplaceAll(content, Placeholder, projectName)
}

func overridePath() (string, bool) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", false
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "agent-init", "templates", "AGENTS.md"), true
}
