package main

import "embed"

// The whole frontend is embedded in the executable, so the app does not
// depend on its working directory and can start from the Windows Run key.
//
//go:embed static
var embeddedStatic embed.FS
