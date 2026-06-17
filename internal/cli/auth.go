package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/happenings-dk/vippsmobilepay-cli/internal/client"
	"github.com/happenings-dk/vippsmobilepay-cli/internal/config"
)

func init() {
	loginCmd := &cobra.Command{
		Use:   "login",
		Short: "Save API credentials and stay logged in",
		Long: `Save Vipps MobilePay API credentials into a profile and verify them by
minting an access token. Future commands authenticate automatically.

Provide credentials via flags (best for agents), env vars, piped stdin
("client_id:client_secret:subscription_key"), or interactive prompts:
  vipps login --client-id <id> --client-secret <secret> --subscription-key <key> --msn <msn>

Use --test for the test environment and --profile for a named sales unit.
Stored in ~/.config/vippsmobilepay/config.yaml with 0600 permissions.`,
		Args: cobra.NoArgs,
		RunE: runLogin,
	}
	loginCmd.Flags().Bool("no-verify", false, "skip verifying the credentials against the API")

	logoutCmd := &cobra.Command{
		Use:   "logout",
		Short: "Remove saved credentials/token for the selected profile",
		Args:  cobra.NoArgs,
		RunE:  runLogout,
	}

	whoamiCmd := &cobra.Command{
		Use:   "whoami",
		Short: "Show the active profile and verify the credentials",
		Args:  cobra.NoArgs,
		RunE:  runWhoami,
	}

	rootCmd.AddCommand(loginCmd, logoutCmd, whoamiCmd)
}

func selectedProfile(cmd *cobra.Command, f *config.File) string {
	return firstNonEmpty(
		flagIfChanged(cmd, "profile"),
		os.Getenv("VIPPS_PROFILE"),
		f.Current,
		config.DefaultProfile,
	)
}

func runLogin(cmd *cobra.Command, _ []string) error {
	id, secret, subKey, source := resolveLoginCreds(cmd)
	if id == "" || secret == "" || subKey == "" {
		return fmt.Errorf("need client id, client secret and subscription key; pass flags, env vars, pipe \"id:secret:key\", or run interactively")
	}

	f, err := config.Load()
	if err != nil {
		return err
	}
	name := selectedProfile(cmd, f)

	prof, _ := f.Get(name)
	prof.ClientID = id
	prof.ClientSecret = secret
	prof.SubscriptionKey = subKey
	if v := firstNonEmpty(flagIfChanged(cmd, "msn"), os.Getenv("VIPPS_MSN")); v != "" {
		prof.MerchantSerial = v
	}
	prof.BaseURL = resolveBaseURL(cmd, prof)
	prof.AccessToken = ""
	prof.TokenExpiry = 0

	if noVerify, _ := cmd.Flags().GetBool("no-verify"); !noVerify {
		c := client.New(
			client.WithBaseURL(prof.BaseURL),
			client.WithCredentials(id, secret, subKey),
			client.WithMerchantSerial(prof.MerchantSerial),
		)
		if err := c.Authenticate(cmd.Context()); err != nil {
			if apiErr := asAPIError(err); apiErr != nil {
				return fmt.Errorf("verification failed (%d %s); credentials not saved", apiErr.StatusCode, apiErr.Message)
			}
			return fmt.Errorf("verification failed: %w; credentials not saved", err)
		}
		tok := c.Token()
		prof.AccessToken = tok.AccessToken
		prof.TokenExpiry = tok.Expiry.Unix()
	}

	f.Set(name, prof)
	if f.Current == "" {
		f.Current = name
	}
	path, err := f.Save()
	if err != nil {
		return fmt.Errorf("save config: %w", err)
	}

	fmt.Printf("Saved credentials (%s) to profile %q (%s) in %s\n", source, name, prof.BaseURL, path)
	if prof.AccessToken != "" {
		fmt.Println("Verified: minted an access token successfully.")
	}
	return nil
}

// resolveLoginCreds returns client id, secret, subscription key, and source.
func resolveLoginCreds(cmd *cobra.Command) (id, secret, subKey, source string) {
	id = strings.TrimSpace(firstNonEmpty(flagIfChanged(cmd, "client-id"), os.Getenv("VIPPS_CLIENT_ID")))
	secret = strings.TrimSpace(firstNonEmpty(flagIfChanged(cmd, "client-secret"), os.Getenv("VIPPS_CLIENT_SECRET")))
	subKey = strings.TrimSpace(firstNonEmpty(flagIfChanged(cmd, "subscription-key"), os.Getenv("VIPPS_SUBSCRIPTION_KEY")))
	if id != "" && secret != "" && subKey != "" {
		return id, secret, subKey, "from flags/env"
	}

	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		sc := bufio.NewScanner(os.Stdin)
		var lines []string
		for sc.Scan() {
			if l := strings.TrimSpace(sc.Text()); l != "" {
				lines = append(lines, l)
			}
		}
		if len(lines) == 1 && strings.Count(lines[0], ":") >= 2 {
			parts := strings.SplitN(lines[0], ":", 3)
			return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), strings.TrimSpace(parts[2]), "from stdin"
		}
		if len(lines) >= 3 {
			return lines[0], lines[1], lines[2], "from stdin"
		}
		return id, secret, subKey, ""
	}

	if id == "" {
		id = promptLine("Client ID: ")
	}
	if secret == "" {
		secret = promptSecret("Client secret: ")
	}
	if subKey == "" {
		subKey = promptSecret("Subscription key: ")
	}
	return id, secret, subKey, "entered interactively"
}

func promptLine(label string) string {
	fmt.Fprint(os.Stderr, label)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.TrimSpace(line)
}

func promptSecret(label string) string {
	fmt.Fprint(os.Stderr, label)
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func runLogout(cmd *cobra.Command, _ []string) error {
	f, err := config.Load()
	if err != nil {
		return err
	}
	name := selectedProfile(cmd, f)
	prof, ok := f.Get(name)
	if !ok || (prof.ClientID == "" && prof.AccessToken == "") {
		fmt.Printf("No saved credentials for profile %q.\n", name)
		return nil
	}
	prof = config.Profile{}
	f.Remove(name)
	_ = prof
	path, err := f.Save()
	if err != nil {
		return err
	}
	fmt.Printf("Removed credentials for profile %q in %s\n", name, path)
	return nil
}

func runWhoami(cmd *cobra.Command, _ []string) error {
	f, err := config.Load()
	if err != nil {
		return err
	}
	p, _ := f.Get(rt.profileName)
	if p.ClientID == "" && os.Getenv("VIPPS_CLIENT_ID") == "" {
		fmt.Printf("Not logged in (profile %q). Run 'vipps login'.\n", rt.profileName)
		return nil
	}
	fmt.Printf("Profile: %s (client %s, MSN %s @ %s)\n", rt.profileName, maskKey(p.ClientID), orNone(p.MerchantSerial), apiClient().BaseURL())

	if err := apiClient().Authenticate(cmd.Context()); err != nil {
		if apiErr := asAPIError(err); apiErr != nil {
			fmt.Printf("Token check: %d (%s)\n", apiErr.StatusCode, apiErr.Message)
			return nil
		}
		return err
	}
	fmt.Println("Verified: access token minted successfully.")
	return nil
}

func orNone(s string) string {
	if s == "" {
		return "(none)"
	}
	return s
}

func maskKey(k string) string {
	if k == "" {
		return "(none)"
	}
	if len(k) <= 8 {
		return "****"
	}
	return k[:4] + "…" + k[len(k)-4:]
}
