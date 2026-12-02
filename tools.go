//go:build tools

// The command line tool this package grows into will use these.
package slug

import (
	_ "github.com/fatih/color"
	_ "github.com/google/uuid"
	_ "github.com/spf13/cobra"
)
