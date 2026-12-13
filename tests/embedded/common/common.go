package common

import "github.com/eliothedeman/quack"

// Common is embedded by commands that want the shared verbose switch.
type Common struct {
	Verbose quack.Bool `short:"v" long:"verbose" help:"verbose output"`
}
