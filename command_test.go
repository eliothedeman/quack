package quack

import "testing"

func TestCommandExample(t *testing.T) {

	var c Group
	c.Group("your mom", func(g *Group) {
		g.Cmd("hello", func(args *struct {
			Count int
		}) error {
			return nil
		}).Cmd("ski", func(args *struct {
			I *Int
		}) error {
			return nil
		})

	})
	c.Cmd("hello", func(args *struct {
		Name string `long:"norm"`
	}) error {
		t.Errorf("my name is %s", args.Name)
		return nil
	})
}
