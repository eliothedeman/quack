package embedded_test

import (
	"context"
	"testing"

	"github.com/eliothedeman/quack"
	"github.com/eliothedeman/quack/tests/embedded/common"
)

type args struct {
	common.Common
	Name quack.String `long:"name"`
}

func TestCrossPackageEmbeddedFlags(t *testing.T) {
	var verbose bool
	app := quack.NewApp("test")
	app.Cmd("run", func(_ context.Context, args *args) error {
		verbose = bool(args.Verbose)
		return nil
	})

	if err := app.RunE(context.Background(), []string{"run", "--verbose"}); err != nil {
		t.Fatalf("RunE: %v", err)
	}
	if !verbose {
		t.Fatal("cross-package embedded --verbose was not bound")
	}
}
