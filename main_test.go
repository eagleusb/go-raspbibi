package main

import (
	"slices"
	"strings"
	"testing"
)

func TestResolveArgs(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		env  string
		want []string
	}{
		{"no args with TR_APP_VERSION", nil, "4.1.0", []string{"route"}},
		{"no args without TR_APP_VERSION", nil, "", nil},
		{"explicit command with TR_APP_VERSION", []string{"prune"}, "4.1.0", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveArgs(tt.args, func(key string) string {
				if key == "TR_APP_VERSION" {
					return tt.env
				}
				return ""
			})
			if !slices.Equal(got, tt.want) {
				t.Errorf("resolveArgs(%v, TR_APP_VERSION=%q) = %v, want %v", tt.args, tt.env, got, tt.want)
			}
		})
	}
}

func TestRootSubcommands(t *testing.T) {
	cfg := defaultConfig()
	cmd := newRootCmd(&cfg)
	var got []string
	for _, sub := range cmd.Commands() {
		got = append(got, sub.Name())
	}
	want := []string{"chown", "mover", "prune", "route", "smart"}
	if !slices.Equal(got, want) {
		t.Errorf("subcommands = %v, want %v", got, want)
	}
}

func TestCommandValidationErrors(t *testing.T) {
	for _, tt := range []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"chown empty path", []string{"chown", "--path", ""}, "--path is required"},
		{"chown unexpected arg", []string{"chown", "extra"}, "unknown command"},
		{"mover empty src", []string{"mover", "--src", ""}, "--src and --dst are required"},
		{"mover invalid algo", []string{"mover", "--algo", "md5"}, "invalid algo"},
		{"route zero timeout", []string{"route", "--timeout", "0s"}, "--timeout must be greater than 0"},
		{"prune negative timeout", []string{"prune", "--timeout", "-1s"}, "--timeout must be greater than 0"},
		{"smart zero timeout", []string{"smart", "--timeout", "0s"}, "--timeout must be greater than 0"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := defaultConfig()
			cmd := newRootCmd(&cfg)
			cmd.SetArgs(tt.args)
			err := cmd.Execute()
			if err == nil {
				t.Fatalf("Execute(%v) succeeded, want error containing %q", tt.args, tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Execute(%v) error = %q, want substring %q", tt.args, err.Error(), tt.wantErr)
			}
		})
	}
}
