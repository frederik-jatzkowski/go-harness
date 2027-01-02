package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"example.com/shop/internal/presentation/cli"
)

func TestCommands(t *testing.T) {
	for _, tc := range []struct {
		args, input, want string
		fails             bool
	}{
		{args: "orders dry-run tea --quantity 2", want: "would order 2 x tea\n"},
		{args: "orders dry-run tea --quantity 0", want: "quantity must be positive", fails: true},
		{args: "orders import", input: "tea\n\ncoffee\n", want: "imported 2 orders\n"},
	} {
		var output bytes.Buffer
		command := cli.NewCommand()
		command.SetArgs(strings.Fields(tc.args))
		command.SetIn(strings.NewReader(tc.input))
		command.SetOut(&output)
		command.SetErr(&output)
		if err := command.Execute(); (err != nil) != tc.fails || !strings.Contains(output.String(), tc.want) {
			t.Errorf("%s: error %v, output %s", tc.args, err, &output)
		}
	}
}
