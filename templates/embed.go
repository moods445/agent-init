package templates

import _ "embed"

//go:embed AGENTS.md.tmpl
var AgentsMD string

//go:embed todo_v1.md
var TodoV1 string

//go:embed bugs_open.md
var BugsOpen string

//go:embed bugs_closed.md
var BugsClosed string
