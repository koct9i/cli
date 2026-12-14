// Package cli extends urfave/cli with human-friendly formats and shell completion.
package cli

import (
	"cmp"
	"context"

	"github.com/urfave/cli/v3"
)

type (
	Command = cli.Command

	Flag = cli.Flag

	IntFlag = struct {
		cli.IntFlag
		ValueCompletion
	}
	Int64Flag = struct {
		cli.Int64Flag
		ValueCompletion
	}
	UintFlag = struct {
		cli.UintFlag
		ValueCompletion
	}
	Uint64Flag = struct {
		cli.Uint64Flag
		ValueCompletion
	}
	Float32Flag = struct {
		cli.Float32Flag
		ValueCompletion
	}
	Float64Flag = struct {
		cli.Float64Flag
		ValueCompletion
	}
	BoolFlag struct {
		cli.BoolFlag
		BoolCompletion
	}
	BoolWithInverseFlag = struct {
		cli.BoolWithInverseFlag
		BoolCompletion
	}
	StringFlag = struct {
		cli.StringFlag
		ValueCompletion
	}
	// StringOptionalFlag accepts a bare flag as "true" or an inline string value.
	StringOptionalFlag = struct {
		StringFlag
		ValueOptional
	}
	IntSliceFlag = struct {
		cli.IntSliceFlag
		ValueSliceCompletion
	}
	Float32SliceFlag = struct {
		cli.Float32SliceFlag
		ValueSliceCompletion
	}
	Float64SliceFlag = struct {
		cli.Float64SliceFlag
		ValueSliceCompletion
	}
	StringSliceFlag = struct {
		cli.StringSliceFlag
		ValueSliceCompletion
	}
	StringMapFlag = struct {
		cli.StringMapFlag
		ValueSliceCompletion
	}
	DurationFlag = struct {
		cli.DurationFlag
		ValueCompletion
	}
	GenericFlag = struct {
		cli.GenericFlag
		ValueCompletion
	}

	Argument = cli.Argument

	IntArg = struct {
		cli.IntArg
		ValueCompletion
	}
	Int64Arg = struct {
		cli.Int64Arg
		ValueCompletion
	}
	UintArg = struct {
		cli.UintArg
		ValueCompletion
	}
	Uint64Arg = struct {
		cli.Uint64Arg
		ValueCompletion
	}
	Float32Arg = struct {
		cli.Float32Arg
		ValueCompletion
	}
	Float64Arg = struct {
		cli.Float64Arg
		ValueCompletion
	}
	StringArg = struct {
		cli.StringArg
		ValueCompletion
	}
	StringMapArgs = struct {
		cli.StringMapArgs
		ValueCompletion
	}
	StringArgs = struct {
		cli.StringArgs
		ValueCompletion
	}

	ExitCoder = cli.ExitCoder
)

// HelpFlag prints help with --help or -h.
// Should be added to the root command together with HideHelp,
// so subcommands inherit its action instead of built-in help.
// Its string value bypasses urfave/cli's built-in boolean help handling.
var HelpFlag = StringOptionalFlag{
	Name:    "help",
	Aliases: []string{"h"},
	Usage:   "show help",
	Hidden:  true,
	Action: func(ctx context.Context, cmd *Command, _ string) (err error) {
		root := cmd.Root()
		var tmpl string
		if cmd == root {
			tmpl = cmp.Or(cmd.CustomRootCommandHelpTemplate, cli.RootCommandHelpTemplate)
		} else {
			tmpl = cli.CommandHelpTemplate
			if len(cmd.VisibleCommands()) > 0 {
				tmpl = cli.SubcommandHelpTemplate
			}
			tmpl = cmp.Or(cmd.CustomHelpTemplate, root.CustomHelpTemplate, tmpl)
		}
		funcs := map[string]any{}
		if cmd.ExtraInfo != nil {
			funcs["ExtraInfo"] = cmd.ExtraInfo
		}
		cli.HelpPrinterCustom(root.Writer, tmpl, cmd, funcs)
		return Exit("", 0)
	},
}

func Exit(message any, exitCode int) ExitCoder {
	return cli.Exit(message, exitCode)
}

func EnvVars(keys ...string) cli.ValueSourceChain {
	return cli.EnvVars(keys...)
}

type NoMoreArguments struct {
	StringArgs
}

func (a *NoMoreArguments) Parse(s []string) ([]string, error) {
	if len(s) > 0 {
		return s, Exit("no more arguments are expected", 1)
	}
	return s, nil
}

var NoArguments = []Argument{
	&NoMoreArguments{},
}

type ValueOptional struct{}

// IsBoolFlag lets a bare --flag be parsed as --flag=true.
func (*ValueOptional) IsBoolFlag() bool {
	return true
}
