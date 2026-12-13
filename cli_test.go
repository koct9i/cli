package cli_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/koct9i/cli"
)

func requireSuccessfulExit(t *testing.T, err error) {
	t.Helper()
	var exit cli.ExitCoder
	if !errors.As(err, &exit) || exit.ExitCode() != 0 {
		t.Fatalf("error = %v, want exit code 0", err)
	}
}

func TestNoArguments(t *testing.T) {
	for _, scope := range []string{"root", "subcommand"} {
		for _, tt := range []struct {
			name    string
			args    []string
			wantErr bool
		}{
			{name: "empty"},
			{name: "flag", args: []string{"--verbose"}},
			{name: "extra argument", args: []string{"extra"}, wantErr: true},
			{name: "multiple arguments", args: []string{"one", "two"}, wantErr: true},
			{name: "flag and argument", args: []string{"--verbose", "extra"}, wantErr: true},
			{name: "empty delimiter", args: []string{"--"}},
			{name: "argument after delimiter", args: []string{"--", "--extra"}, wantErr: true},
		} {
			t.Run(scope+"/"+tt.name, func(t *testing.T) {
				called := false
				var handled error
				root := &cli.Command{
					Name: "sand", Writer: io.Discard, ErrWriter: io.Discard,
					ExitErrHandler: func(_ context.Context, _ *cli.Command, err error) { handled = err },
				}
				target := root
				args := []string{"sand"}
				if scope == "subcommand" {
					target = &cli.Command{Name: "run"}
					root.Commands = []*cli.Command{target}
					args = append(args, "run")
				}
				target.Arguments = cli.NoArguments
				target.Flags = []cli.Flag{&cli.BoolFlag{Name: "verbose"}}
				target.Action = func(context.Context, *cli.Command) error {
					called = true
					return nil
				}
				err := root.Run(t.Context(), append(args, tt.args...))
				if !tt.wantErr {
					if err != nil || !called {
						t.Fatalf("error = %v, action called = %t; want success", err, called)
					}
					return
				}
				var exit cli.ExitCoder
				if !errors.As(err, &exit) || exit.ExitCode() != 1 || err.Error() != "no more arguments are expected" {
					t.Fatalf("error = %v, want no more arguments with exit code 1", err)
				}
				if called || !errors.Is(handled, err) {
					t.Fatalf("action called = %t, handled error = %v; want only error handling", called, handled)
				}
			})
		}
	}
}

func TestNoMoreArgumentsAfterDeclaredArgument(t *testing.T) {
	for _, tt := range []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{name: "declared value", args: []string{"value"}},
		{name: "extra value", args: []string{"value", "extra"}, wantErr: true},
		{name: "extra value after delimiter", args: []string{"value", "--", "--extra"}, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var value string
			called := false
			root := &cli.Command{
				Name: "sand", Writer: io.Discard, ErrWriter: io.Discard,
				ExitErrHandler: func(context.Context, *cli.Command, error) {},
				Arguments: []cli.Argument{
					&cli.StringArg{Name: "value", Destination: &value},
					&cli.NoMoreArguments{},
				},
				Action: func(context.Context, *cli.Command) error {
					called = true
					return nil
				},
			}
			err := root.Run(t.Context(), append([]string{"sand"}, tt.args...))
			if tt.wantErr {
				var exit cli.ExitCoder
				if !errors.As(err, &exit) || exit.ExitCode() != 1 {
					t.Fatalf("error = %v, want exit code 1", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if value != "value" || called == tt.wantErr {
				t.Fatalf("value = %q, action called = %t; want value parsed and action called = %t", value, called, !tt.wantErr)
			}
		})
	}
}

func TestEnvVarsFlagPrecedence(t *testing.T) {
	const primary, fallback = "CLI_TEST_PROFILE", "CLI_TEST_PROFILE_FALLBACK"
	for _, tt := range []struct {
		name    string
		env     map[string]string
		args    []string
		want    string
		wantSet bool
	}{
		{name: "default", want: "default"},
		{name: "fallback", env: map[string]string{fallback: "fallback"}, want: "fallback", wantSet: true},
		{
			name: "first source wins", env: map[string]string{primary: "primary", fallback: "fallback"},
			want: "primary", wantSet: true,
		},
		{
			name: "empty first source", env: map[string]string{primary: "", fallback: "fallback"},
			wantSet: true,
		},
		{
			name: "command line overrides", env: map[string]string{primary: "environment"},
			args: []string{"--profile", "command-line"}, want: "command-line", wantSet: true,
		},
		{
			name: "alias overrides", env: map[string]string{primary: "environment"},
			args: []string{"-p", "command-line"}, want: "command-line", wantSet: true,
		},
		{
			name: "empty command line override", env: map[string]string{primary: "environment"},
			args: []string{"--profile="}, wantSet: true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range []string{primary, fallback} {
				t.Setenv(key, "") // Restore the original environment after each case.
				if value, ok := tt.env[key]; ok {
					t.Setenv(key, value)
				} else if err := os.Unsetenv(key); err != nil {
					t.Fatal(err)
				}
			}
			var profile string
			flag := &cli.StringFlag{
				Name: "profile", Aliases: []string{"p"}, Value: "default", Destination: &profile,
				Sources: cli.EnvVars(primary, fallback),
			}
			root := &cli.Command{
				Name: "sand", Writer: io.Discard, ErrWriter: io.Discard,
				Flags:  []cli.Flag{flag},
				Action: func(context.Context, *cli.Command) error { return nil },
			}
			if err := root.Run(t.Context(), append([]string{"sand"}, tt.args...)); err != nil {
				t.Fatal(err)
			}
			if profile != tt.want || flag.IsSet() != tt.wantSet {
				t.Fatalf("profile = %q, set = %t; want %q, set = %t", profile, flag.IsSet(), tt.want, tt.wantSet)
			}
		})
	}
}

func TestValueOptionalParsing(t *testing.T) {
	for _, tt := range []struct {
		name        string
		args        []string
		wantValue   string
		wantArgs    []string
		wantSet     bool
		wantVerbose bool
	}{
		{name: "unset", args: []string{"payload"}, wantValue: "auto", wantArgs: []string{"payload"}},
		{name: "bare flag", args: []string{"--format", "payload"}, wantValue: "true", wantArgs: []string{"payload"}, wantSet: true},
		{name: "bare alias", args: []string{"-f", "payload"}, wantValue: "true", wantArgs: []string{"payload"}, wantSet: true},
		{name: "inline value", args: []string{"--format=json", "payload"}, wantValue: "json", wantArgs: []string{"payload"}, wantSet: true},
		{name: "inline alias", args: []string{"-f=json"}, wantValue: "json", wantSet: true},
		{name: "empty value uses true", args: []string{"--format="}, wantValue: "true", wantSet: true},
		{name: "false value", args: []string{"--format=false"}, wantValue: "false", wantSet: true},
		{
			name: "separate word stays positional", args: []string{"--format", "json", "payload"},
			wantValue: "true", wantArgs: []string{"json", "payload"}, wantSet: true,
		},
		{
			name: "following flag", args: []string{"--format", "--verbose", "payload"},
			wantValue: "true", wantArgs: []string{"payload"}, wantSet: true, wantVerbose: true,
		},
		{name: "delimiter", args: []string{"--", "--format"}, wantValue: "auto", wantArgs: []string{"--format"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var value string
			var verbose bool
			var positional []string
			flag := &struct {
				cli.StringFlag
				cli.ValueOptional
			}{Name: "format", Aliases: []string{"f"}, Value: "auto", Destination: &value}
			root := &cli.Command{
				Name: "sand", Writer: io.Discard, ErrWriter: io.Discard,
				Flags: []cli.Flag{flag, &cli.BoolFlag{Name: "verbose", Destination: &verbose}},
				Action: func(_ context.Context, command *cli.Command) error {
					positional = slices.Clone(command.Args().Slice())
					return nil
				},
			}
			if err := root.Run(t.Context(), append([]string{"sand"}, tt.args...)); err != nil {
				t.Fatal(err)
			}
			if value != tt.wantValue || flag.IsSet() != tt.wantSet || verbose != tt.wantVerbose {
				t.Errorf("value = %q, set = %t, verbose = %t; want %q, set = %t, verbose = %t", value, flag.IsSet(), verbose, tt.wantValue, tt.wantSet, tt.wantVerbose)
			}
			if !slices.Equal(positional, tt.wantArgs) {
				t.Errorf("positional arguments = %q, want %q", positional, tt.wantArgs)
			}
		})
	}
}

func TestHelpFlagTemplates(t *testing.T) {
	for _, tt := range []struct {
		name              string
		args              []string
		rootTemplate      string
		inheritedTemplate string
		commandTemplate   string
		extraInfo         bool
		want              string
		wantFragments     []string
	}{
		{
			name: "root template", rootTemplate: "root:{{.Name}}\n",
			inheritedTemplate: "child:{{.Name}}\n", want: "root:sand\n",
		},
		{
			name: "command template", args: []string{"configure"},
			inheritedTemplate: "inherited:{{.Name}}\n", commandTemplate: "own:{{.FullName}}\n",
			want: "own:sand configure\n",
		},
		{
			name: "inherited template", args: []string{"configure"},
			rootTemplate: "root:{{.Name}}\n", inheritedTemplate: "inherited:{{.FullName}}\n",
			want: "inherited:sand configure\n",
		},
		{
			name: "nested inherited template", args: []string{"group", "show"},
			inheritedTemplate: "inherited:{{.FullName}}\n", want: "inherited:sand group show\n",
		},
		{
			name: "group template", args: []string{"group"},
			inheritedTemplate: "custom:{{.Name}}\n", want: "custom:group\n",
		},
		{
			name: "root extra info", rootTemplate: "{{.Name}}:{{index (ExtraInfo) \"source\"}}\n",
			want: "sand:root\n",
		},
		{
			name: "command extra info", args: []string{"configure"}, extraInfo: true,
			inheritedTemplate: "{{.Name}}:{{index (ExtraInfo) \"source\"}}\n", want: "configure:command\n",
		},
		{
			name: "default root template", wantFragments: []string{"NAME:\n   sand", "COMMANDS:", "configure"},
		},
		{
			name: "default command template", args: []string{"configure"},
			wantFragments: []string{"NAME:\n   sand configure", "Configure settings"},
		},
		{
			name: "default group template", args: []string{"group"},
			wantFragments: []string{"NAME:\n   sand group", "COMMANDS:", "\n   show"},
		},
	} {
		for _, name := range []string{"--help", "-h"} {
			t.Run(tt.name+"/"+name, func(t *testing.T) {
				var output, diagnostics bytes.Buffer
				flag := cli.HelpFlag
				unexpectedAction := func(context.Context, *cli.Command) error {
					t.Fatal("command action ran while showing help")
					return nil
				}
				// Disable built-in help so descendants run the inherited flag's action.
				root := &cli.Command{
					Name: "sand", HideHelp: true, Writer: &output, ErrWriter: &diagnostics,
					CustomRootCommandHelpTemplate: tt.rootTemplate,
					CustomHelpTemplate:            tt.inheritedTemplate,
					ExitErrHandler:                func(context.Context, *cli.Command, error) {},
					ExtraInfo:                     func() map[string]string { return map[string]string{"source": "root"} },
					Flags:                         []cli.Flag{&flag, &cli.StringFlag{Name: "token", Required: true}},
					Action:                        unexpectedAction,
					Commands: []*cli.Command{
						{
							Name: "configure", Usage: "Configure settings", CustomHelpTemplate: tt.commandTemplate,
							Action: unexpectedAction,
						},
						{
							Name: "group", Action: unexpectedAction,
							Commands: []*cli.Command{{Name: "show", Action: unexpectedAction}},
						},
					},
				}
				if tt.extraInfo {
					root.Commands[0].ExtraInfo = func() map[string]string { return map[string]string{"source": "command"} }
				}
				args := append([]string{"sand"}, tt.args...)
				if err := root.Run(t.Context(), append(args, name)); err != nil {
					var exit cli.ExitCoder
					if !errors.As(err, &exit) || exit.ExitCode() != 0 {
						t.Fatalf("help returned %v, want success", err)
					}
				}
				if tt.wantFragments == nil && output.String() != tt.want {
					t.Errorf("help output = %q, want %q", output.String(), tt.want)
				}
				for _, fragment := range tt.wantFragments {
					if !strings.Contains(output.String(), fragment) {
						t.Errorf("help output = %q, want %q", output.String(), fragment)
					}
				}
				if diagnostics.Len() != 0 {
					t.Errorf("unexpected diagnostics: %q", diagnostics.String())
				}
			})
		}
	}
}
