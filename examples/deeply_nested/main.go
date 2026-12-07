package main

import (
	"github.com/eliothedeman/quack"
)

type a struct {
}

type b struct {
}

type c struct {
	XX string `default:"YYY" short:"x"`
	Y  int    `help:"this is a help message"`
	Z  bool   `default:"true"`
}

func (c) Help() string {
	return "the nested c command"
}

func main() {
	g := quack.NewApp("a")
	g.Help("This is the root command").Group("b", func(g *quack.Group) {
		g.Cmd("c", func(args *c) error {
			return nil
		})
	}).Run(nil)
}
