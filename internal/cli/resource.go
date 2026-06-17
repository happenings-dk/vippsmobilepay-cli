package cli

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/spf13/cobra"
)

// runRequest performs a request and prints the JSON response.
func runRequest(cmd *cobra.Command, method, path string, query url.Values, body json.RawMessage) error {
	raw, err := apiClient().Do(cmd.Context(), method, path, query, body)
	if err != nil {
		return err
	}
	return emit(raw)
}

// endpoint declares one API operation. Path placeholders like {ledgerId} are
// filled, in order, from positional arguments named in args.
type endpoint struct {
	use    string
	short  string
	method string
	path   string
	args   []string
	body   bool // expose -d/-f
	query  bool // expose -q
}

func (e endpoint) command() *cobra.Command {
	use := e.use
	for _, a := range e.args {
		use += " <" + a + ">"
	}
	c := &cobra.Command{
		Use:   use,
		Short: e.short,
		Args:  cobra.ExactArgs(len(e.args)),
		RunE: func(cmd *cobra.Command, a []string) error {
			path := e.path
			for i, name := range e.args {
				path = strings.Replace(path, "{"+name+"}", url.PathEscape(a[i]), 1)
			}
			var q url.Values
			if e.query {
				var err error
				if q, err = queryFromFlags(cmd); err != nil {
					return err
				}
			}
			var body json.RawMessage
			if e.body {
				var err error
				if body, err = bodyFromFlags(cmd); err != nil {
					return err
				}
			}
			method := e.method
			if method == "" {
				method = "GET"
			}
			return runRequest(cmd, method, path, q, body)
		},
	}
	if e.query {
		bindQueryFlag(c)
	}
	if e.body {
		bindBodyFlags(c)
	}
	return c
}

// group builds a parent command with the given endpoint subcommands.
func group(use string, aliases []string, short string, endpoints []endpoint) *cobra.Command {
	c := &cobra.Command{Use: use, Aliases: aliases, Short: short}
	for _, e := range endpoints {
		c.AddCommand(e.command())
	}
	return c
}
