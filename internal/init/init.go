// Package init scaffolds agent project files serially.
package init

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/moods445/agent-init/internal/template"
	"github.com/moods445/agent-init/templates"
)

// Options controls a single run.
type Options struct {
	Dir          string
	Name         string
	TemplatePath string
	Force        bool
	DryRun       bool
}

// Result summarizes what happened.
type Result struct {
	Created     int
	Overwritten int
	Skipped     int
}

type item struct {
	rel string
	// content is resolved right before writing.
	content func() string
	// userOwned files are never overwritten, even with Force.
	userOwned bool
}

// Run performs the initialization serially and reports actions to out.
func Run(out io.Writer, opts Options) (Result, error) {
	var res Result

	dir, err := filepath.Abs(opts.Dir)
	if err != nil {
		return res, err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return res, fmt.Errorf("target directory %q: %w", opts.Dir, err)
	}
	if !info.IsDir() {
		return res, fmt.Errorf("target %q is not a directory", opts.Dir)
	}

	name := opts.Name
	if name == "" {
		name = filepath.Base(dir)
	}

	agentsTmpl, err := template.LoadAGENTS(opts.TemplatePath)
	if err != nil {
		return res, err
	}

	items := []item{
		{rel: "AGENTS.md", content: func() string { return template.Render(agentsTmpl, name) }},
		{rel: filepath.Join("todos", "todo_v1.md"), content: func() string { return template.Render(templates.TodoV1, name) }},
		{rel: filepath.Join("bugs", "open.md"), content: func() string { return template.Render(templates.BugsOpen, name) }},
		{rel: filepath.Join("bugs", "closed.md"), content: func() string { return template.Render(templates.BugsClosed, name) }},
		{rel: filepath.Join("docs", "bugs", ".gitkeep"), content: func() string { return "" }},
		{rel: "README.md", content: func() string { return fmt.Sprintf("# %s\n\n<!-- 一句话说明项目用途 -->\n", name) }, userOwned: true},
	}

	createdVerb, overwriteVerb := "created", "overwritten"
	if opts.DryRun {
		createdVerb, overwriteVerb = "would create", "would overwrite"
	}

	for _, it := range items {
		path := filepath.Join(dir, it.rel)
		rel := filepath.ToSlash(it.rel)

		if _, err := os.Stat(path); err == nil {
			if it.userOwned || !opts.Force {
				res.Skipped++
				fmt.Fprintf(out, "skipped  %s (exists)\n", rel)
				continue
			}
			res.Overwritten++
			if !opts.DryRun {
				if err := writeFile(path, it.content()); err != nil {
					return res, err
				}
			}
			fmt.Fprintf(out, "%s  %s\n", overwriteVerb, rel)
			continue
		}

		res.Created++
		if !opts.DryRun {
			if err := writeFile(path, it.content()); err != nil {
				return res, err
			}
		}
		fmt.Fprintf(out, "%s  %s\n", createdVerb, rel)
	}

	return res, nil
}

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create directory for %q: %w", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write %q: %w", path, err)
	}
	return nil
}
