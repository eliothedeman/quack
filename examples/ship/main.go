// Command ship is a complete quack example. It shows nested command groups,
// typed flags, defaults, environment overrides, positional arguments, repeated
// flags, a custom parser, a root action, shared embedded flags, context-aware
// handlers, and help at every level.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/eliothedeman/quack"
)

const version = "0.1.0"

func verbose(enabled bool, msg string) {
	if enabled {
		fmt.Println("verbose:", msg)
	}
}

// CommonArgs is embedded by the root action and commands that want the shared
// verbose switch. Quack flattens exported embedded structs into flags.
type CommonArgs struct {
	Verbose quack.Bool `short:"v" long:"verbose" help:"enable verbose output"`
}

type rootArgs struct {
	CommonArgs
}

func main() {
	app := quack.NewApp("ship")
	app.Help("Plan and apply service deployments without the YAML.")

	app.Root(func(_ context.Context, args *rootArgs) error {
		verbose(bool(args.Verbose), "root action")
		fmt.Println("ship: choose a command, or run 'ship --help'.")
		return nil
	})

	app.Group("deploy", func(g *quack.Group) {
		g.Help("Plan, apply, and inspect deployments.")
		g.Cmd("plan", func(_ context.Context, args *planArgs) error {
			args.print()
			return nil
		})
		g.Cmd("apply", func(_ context.Context, args *applyArgs) error {
			return args.apply()
		})
		g.Cmd("status", func(_ context.Context, args *statusArgs) error {
			return args.print()
		})
		g.Cmd("targets", func(_ context.Context, args *targetsArgs) error {
			args.print()
			return nil
		})
	})

	app.Group("config", func(g *quack.Group) {
		g.Help("Inspect the effective configuration.")
		g.Cmd("show", func(_ context.Context, args *configArgs) error {
			args.print()
			return nil
		})
	})

	app.Cmd("version", func(_ context.Context, _ *versionArgs) error {
		fmt.Printf("ship %s\n", version)
		return nil
	})

	app.Run(context.Background(), nil)
}

type planArgs struct {
	CommonArgs
	Service  quack.String   `short:"s" long:"service" default:"api" help:"service to deploy"`
	Image    quack.String   `short:"i" long:"image" default:"ghcr.io/acme/api:latest" help:"image to run"`
	Replicas quack.Int      `short:"r" long:"replicas" default:"3" help:"number of replicas"`
	CPU      quack.Float    `short:"c" long:"cpu" default:"0.5" help:"CPU limit per replica"`
	Timeout  quack.Duration `short:"t" long:"timeout" default:"30s" help:"rollout timeout"`
	Strategy Strategy       `long:"strategy" default:"rolling" help:"rollout strategy (rolling, bluegreen, or canary)"`
	Region   quack.String   `long:"region" default:"us-east-1" env:"SHIP_REGION" help:"target region"`
	Labels   []quack.String `short:"l" long:"label" help:"labels to attach"`
}

func (*planArgs) Help() string {
	return "Show what would be deployed, without changing anything."
}

func (p *planArgs) print() {
	verbose(bool(p.Verbose), "resolved deployment settings")
	fmt.Printf("Plan for %s\n\n", p.Service)
	fmt.Printf("  %-9s %s\n", "image", p.Image)
	fmt.Printf("  %-9s %s\n", "region", p.Region)
	fmt.Printf("  %-9s %d\n", "replicas", p.Replicas)
	fmt.Printf("  %-9s %.2f\n", "cpu", float64(p.CPU))
	fmt.Printf("  %-9s %s\n", "timeout", time.Duration(p.Timeout))
	fmt.Printf("  %-9s %s\n", "strategy", p.Strategy)
	if len(p.Labels) > 0 {
		fmt.Printf("  %-9s %v\n", "labels", p.Labels)
	}
}

type applyArgs struct {
	CommonArgs
	Service  quack.String   `short:"s" long:"service" default:"api" help:"service to deploy"`
	Replicas quack.Int      `short:"r" long:"replicas" default:"3" help:"number of replicas"`
	Timeout  quack.Duration `short:"t" long:"timeout" default:"30s" help:"rollout timeout"`
	Strategy Strategy       `long:"strategy" default:"rolling" help:"rollout strategy (rolling, bluegreen, or canary)"`
}

func (*applyArgs) Help() string {
	return "Roll out the current image with a new strategy."
}

func (a *applyArgs) apply() error {
	verbose(bool(a.Verbose), "applying rollout")
	replicas := a.Replicas
	if replicas > 10 {
		return fmt.Errorf("refusing to apply: %d replicas exceeds the demo limit of 10", replicas)
	}

	fmt.Printf("Applied %s\n\n", a.Service)
	fmt.Printf("  %-9s %d\n", "replicas", replicas)
	fmt.Printf("  %-9s %s\n", "strategy", a.Strategy)
	fmt.Printf("  %-9s %s\n", "timeout", time.Duration(a.Timeout))
	fmt.Println("\nDone. This is a demo; nothing was actually deployed.")
	return nil
}

type statusArgs struct {
	CommonArgs
	Service quack.String `short:"s" long:"service" default:"api" help:"service to inspect"`
	Format  quack.String `long:"format" default:"table" help:"output format (table or json)"`
}

func (*statusArgs) Help() string {
	return "Show the current state of a service."
}

func (s *statusArgs) print() error {
	verbose(bool(s.Verbose), "showing service status")
	switch string(s.Format) {
	case "table":
		fmt.Printf("Service: %s\n", s.Service)
		fmt.Println("Ready:   2/3")
		fmt.Println("Version: 2026.12.06")
	case "json":
		b, err := json.Marshal(struct {
			Service string `json:"service"`
			Ready   int    `json:"ready"`
			Desired int    `json:"desired"`
		}{
			Service: string(s.Service),
			Ready:   2,
			Desired: 3,
		})
		if err != nil {
			return err
		}
		fmt.Println(string(b))
	default:
		return fmt.Errorf("unknown format %q (want table or json)", s.Format)
	}
	return nil
}

type targetsArgs struct {
	CommonArgs
	Services []quack.String `arg:"+" help:"services to target"`
}

func (*targetsArgs) Help() string {
	return "Print the services selected by positional targets."
}

func (t *targetsArgs) print() {
	verbose(bool(t.Verbose), "expanding positional targets")
	for _, service := range t.Services {
		fmt.Println(service)
	}
}

type configArgs struct {
	CommonArgs
	Region   quack.String `long:"region" default:"us-east-1" env:"SHIP_REGION" help:"default deployment region"`
	Strategy Strategy     `long:"strategy" default:"rolling" env:"SHIP_STRATEGY" help:"default rollout strategy"`
}

func (*configArgs) Help() string {
	return "Show the effective configuration."
}

func (c *configArgs) print() {
	verbose(bool(c.Verbose), "using effective configuration")
	fmt.Printf("%-9s %s\n", "region", c.Region)
	fmt.Printf("%-9s %s\n", "strategy", c.Strategy)
}

type versionArgs struct{}

func (*versionArgs) Help() string {
	return "Print the ship version."
}

// Strategy is a custom quack type. Parse validates user input and TypeName
// chooses the placeholder shown in help.
type Strategy string

func (s *Strategy) Parse(raw string) error {
	switch raw {
	case "rolling", "bluegreen", "canary":
		*s = Strategy(raw)
		return nil
	}
	return fmt.Errorf("unknown strategy %q (want rolling, bluegreen, or canary)", raw)
}

func (*Strategy) TypeName() string {
	return "mode"
}
