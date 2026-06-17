package cli

import (
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	apiCmd := &cobra.Command{
		Use:   "api <method> <path>",
		Short: "Make a raw authenticated request to any Vipps MobilePay endpoint",
		Long: `Make a raw request to any Vipps MobilePay endpoint.

This is the escape hatch for endpoints the typed commands don't model. The
method defaults to GET when only a path is given. The access token,
subscription key and Merchant-Serial-Number headers are added automatically.

Examples:
  vipps api GET /management/v1/sales-units
  vipps api GET /settlement/v1/ledgers
  vipps api GET /report/v2/ledgers/<ledgerId>/funds/feed --query cursor=<c>
  vipps api POST /management/v1/product-orders -d '{...}'`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			method, path := "GET", args[0]
			if len(args) == 2 {
				method, path = strings.ToUpper(args[0]), args[1]
			}
			q, err := queryFromFlags(cmd)
			if err != nil {
				return err
			}
			body, err := bodyFromFlags(cmd)
			if err != nil {
				return err
			}
			return runRequest(cmd, method, path, q, body)
		},
	}
	bindQueryFlag(apiCmd)
	bindBodyFlags(apiCmd)
	rootCmd.AddCommand(apiCmd)
}
