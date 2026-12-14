package cmd

import (
	"io"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// TestFlagErrorIntegerRange feeds flagError the errors pflag itself returns,
// so it holds whatever pflag wraps, or doesn't, in them.
func TestFlagErrorIntegerRange(t *testing.T) {
	tests := []struct {
		name string
		arg  string
		want string
	}{
		{"int too big", "--n=99999999999999999999", `invalid --n value "99999999999999999999": is out of range`},
		{"int too small", "--n=-99999999999999999999", `invalid --n value "-99999999999999999999": is out of range`},
		{"int not a number", "--n=abc", `invalid --n value "abc": must be a whole number`},
		{"int8 past its size", "--small=200", `invalid --small value "200": is out of range`},
		{"uint64 past its size", "--big=18446744073709551616", `invalid --big value "18446744073709551616": is out of range`},
		{"uint below zero", "--count=-1", `invalid --count value "-1": must be a whole number`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
			fs.SetOutput(io.Discard)
			fs.Int("n", 0, "")
			fs.Int8("small", 0, "")
			fs.Uint64("big", 0, "")
			fs.Uint("count", 0, "")
			err := fs.Parse([]string{tt.arg})
			if err == nil {
				t.Fatalf("parsing %s: no error", tt.arg)
			}
			got := flagError(&cobra.Command{Use: "test"}, err)
			if got.Error() != tt.want {
				t.Errorf("flagError(%s):\n got: %s\nwant: %s", tt.arg, got, tt.want)
			}
		})
	}
}
