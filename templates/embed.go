package templates

import _ "embed"

//go:embed AGENTS.md.tmpl
var AgentsMD string

//go:embed todo_v0.1.md
var TodoV01 string

//go:embed bugs-README.md
var BugsReadme string
