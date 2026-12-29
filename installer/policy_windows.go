package installer

import _ "embed"

//go:embed service.ps1
var PolicyScript string

//go:embed launch.ps1
var PolicyLauncher string
