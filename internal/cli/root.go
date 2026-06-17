// Package cli implements the vipps CLI over the Vipps MobilePay management and
// reporting APIs (Management, Report, Sales, Donations).
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/happenings-dk/vippsmobilepay-cli/internal/client"
	"github.com/happenings-dk/vippsmobilepay-cli/internal/config"
	"github.com/happenings-dk/vippsmobilepay-cli/internal/output"
)

// rt holds per-invocation resolved settings, populated in PersistentPreRunE.
var rt struct {
	client      *client.Client
	compact     bool
	profileName string
}

var rootCmd = &cobra.Command{
	Use:   "vipps",
	Short: "Vipps MobilePay management & reporting CLI",
	Long: `vipps is a command-line client for the Vipps MobilePay management and
reporting APIs: Management, Report, Sales and Donations.

It exchanges your API keys for an access token (managing/caching it for you)
and prints JSON responses to stdout — ideal for agents and scripts. Errors go
to stderr with a non-zero exit code.

Log in once with 'vipps login'; switch sales units/environments with
'vipps profile use'. Any endpoint is reachable directly with 'vipps api'.`,
	SilenceUsage:      true,
	SilenceErrors:     true,
	PersistentPreRunE: resolveRuntime,
}

// Execute runs the root command with a signal-aware context.
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		if apiErr := asAPIError(err); apiErr != nil && len(apiErr.Body) > 0 {
			_ = output.Render(os.Stderr, apiErr.Body, rt.compact)
		}
		os.Exit(1)
	}
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.String("client-id", "", "API client ID (overrides profile and VIPPS_CLIENT_ID)")
	pf.String("client-secret", "", "API client secret (overrides profile and VIPPS_CLIENT_SECRET)")
	pf.String("subscription-key", "", "Ocp-Apim-Subscription-Key (overrides profile and VIPPS_SUBSCRIPTION_KEY)")
	pf.String("msn", "", "Merchant Serial Number (overrides profile and VIPPS_MSN)")
	pf.StringP("profile", "p", "", "account profile to use (env VIPPS_PROFILE)")
	pf.String("base-url", "", "API base URL (default production)")
	pf.Bool("test", false, "use the test host (apitest.vipps.no)")
	pf.BoolP("compact", "c", false, "emit single-line JSON instead of pretty-printed")
	pf.BoolP("json", "j", true, "output JSON (always on; kept for clarity)")
}

func resolveRuntime(cmd *cobra.Command, _ []string) error {
	f, err := config.Load()
	if err != nil {
		return err
	}

	profileName := firstNonEmpty(
		flagIfChanged(cmd, "profile"),
		os.Getenv("VIPPS_PROFILE"),
		f.Current,
		config.DefaultProfile,
	)
	rt.profileName = profileName
	p, _ := f.Get(profileName)

	baseURL := resolveBaseURL(cmd, p)
	clientID := firstNonEmpty(flagIfChanged(cmd, "client-id"), os.Getenv("VIPPS_CLIENT_ID"), p.ClientID)
	clientSecret := firstNonEmpty(flagIfChanged(cmd, "client-secret"), os.Getenv("VIPPS_CLIENT_SECRET"), p.ClientSecret)
	subKey := firstNonEmpty(flagIfChanged(cmd, "subscription-key"), os.Getenv("VIPPS_SUBSCRIPTION_KEY"), p.SubscriptionKey)
	msn := firstNonEmpty(flagIfChanged(cmd, "msn"), os.Getenv("VIPPS_MSN"), p.MerchantSerial)

	compact, _ := cmd.Flags().GetBool("compact")
	rt.compact = compact

	opts := []client.Option{client.WithBaseURL(baseURL)}
	if clientID != "" || clientSecret != "" || subKey != "" {
		opts = append(opts, client.WithCredentials(clientID, clientSecret, subKey))
	}
	if msn != "" {
		opts = append(opts, client.WithMerchantSerial(msn))
	}
	if p.AccessToken != "" {
		opts = append(opts, client.WithToken(client.Token{AccessToken: p.AccessToken, Expiry: time.Unix(p.TokenExpiry, 0)}))
	}
	opts = append(opts, client.WithOnRefresh(persistToken(profileName)))
	rt.client = client.New(opts...)
	return nil
}

func resolveBaseURL(cmd *cobra.Command, p config.Profile) string {
	if v := flagIfChanged(cmd, "base-url"); v != "" {
		return v
	}
	if v := os.Getenv("VIPPS_BASE_URL"); v != "" {
		return v
	}
	if test, _ := cmd.Flags().GetBool("test"); test {
		return client.TestBaseURL
	}
	if p.BaseURL != "" {
		return p.BaseURL
	}
	return client.DefaultBaseURL
}

// persistToken caches a refreshed token into the profile.
func persistToken(name string) func(client.Token) {
	return func(t client.Token) {
		f, err := config.Load()
		if err != nil {
			return
		}
		p, _ := f.Get(name)
		p.AccessToken = t.AccessToken
		p.TokenExpiry = t.Expiry.Unix()
		f.Set(name, p)
		_, _ = f.Save()
	}
}

func apiClient() *client.Client { return rt.client }

func emit(raw json.RawMessage) error {
	return output.Render(os.Stdout, raw, rt.compact)
}

func asAPIError(err error) *client.APIError {
	if e, ok := err.(*client.APIError); ok {
		return e
	}
	return nil
}

func flagIfChanged(cmd *cobra.Command, name string) string {
	if cmd.Flags().Changed(name) {
		v, _ := cmd.Flags().GetString(name)
		return v
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func bindBodyFlags(cmd *cobra.Command) {
	cmd.Flags().StringP("data", "d", "", "raw JSON request body")
	cmd.Flags().StringArrayP("field", "f", nil, "body field as key=value (repeatable); values parsed as JSON when possible")
}

func bindQueryFlag(cmd *cobra.Command) {
	cmd.Flags().StringArrayP("query", "q", nil, "query parameter as key=value (repeatable)")
}
