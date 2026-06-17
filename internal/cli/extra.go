package cli

import (
	"encoding/json"
	"time"

	"github.com/spf13/cobra"
)

func init() {
	tokenCmd := &cobra.Command{
		Use:   "token",
		Short: "Mint (or reuse) an access token and print it",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := apiClient().Authenticate(cmd.Context()); err != nil {
				return err
			}
			tok := apiClient().Token()
			out, _ := json.Marshal(map[string]any{
				"access_token": tok.AccessToken,
				"expires_at":   tok.Expiry.UTC().Format(time.RFC3339),
				"expires_in":   int64(time.Until(tok.Expiry).Seconds()),
			})
			return emit(out)
		},
	}
	rootCmd.AddCommand(tokenCmd)
}
