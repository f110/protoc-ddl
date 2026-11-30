package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/pflag"
	"go.f110.dev/xerrors"

	"go.f110.dev/protoc-ddl/migrate"
)

type options struct {
	SchemaFile string
	Driver     string
	DSN        string
	Execute    bool
}

func do(args []string) error {
	opt := &options{}
	fs := pflag.NewFlagSet("migrate", pflag.ContinueOnError)
	fs.StringVar(&opt.SchemaFile, "schema", "", "Schema file path")
	fs.StringVar(&opt.Driver, "driver", "", "Database driver name")
	fs.StringVar(&opt.DSN, "dsn", "", "DSN of target database")
	fs.BoolVarP(&opt.Execute, "execute", "f", false, "Execute migration")
	if err := fs.Parse(args); err != nil {
		return xerrors.WithStack(err)
	}

	var driver migrate.Driver
	switch opt.Driver {
	case "mysql":
		driver = migrate.MySQL(opt.DSN)
	case "sqlite":
		driver = migrate.SQLite(opt.DSN)
	default:
		return xerrors.Newf("unknown driver: %s", opt.Driver)
	}
	migrateOpts := []migrate.Option{migrate.WithOutput(os.Stdout)}
	if opt.Execute {
		migrateOpts = append(migrateOpts, migrate.WithExecute())
	}

	return migrate.Run(context.Background(), migrate.SchemaFile(opt.SchemaFile), driver, migrateOpts...)
}

func main() {
	if err := do(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "%+v", err)
		os.Exit(1)
	}
}
