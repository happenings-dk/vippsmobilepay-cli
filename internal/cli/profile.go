package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/happenings-dk/vippsmobilepay-cli/internal/config"
)

func init() {
	profileCmd := &cobra.Command{
		Use:     "profile",
		Aliases: []string{"profiles", "account-switch"},
		Short:   "Manage and switch between Vipps MobilePay account profiles",
	}

	profileCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List configured profiles (the active one is marked *)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			f, err := config.Load()
			if err != nil {
				return err
			}
			names := f.Names()
			if len(names) == 0 {
				fmt.Println("No profiles yet. Run 'vipps login' to create one.")
				return nil
			}
			current := f.CurrentName()
			for _, n := range names {
				marker := "  "
				if n == current {
					marker = "* "
				}
				p, _ := f.Get(n)
				fmt.Printf("%s%s  (client %s)\n", marker, n, maskKey(p.ClientID))
			}
			return nil
		},
	})

	profileCmd.AddCommand(&cobra.Command{
		Use:   "use <name>",
		Short: "Switch the active profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			f, err := config.Load()
			if err != nil {
				return err
			}
			if _, ok := f.Get(name); !ok {
				return fmt.Errorf("no profile named %q; create it with 'vipps login -p %s'", name, name)
			}
			f.Current = name
			path, err := f.Save()
			if err != nil {
				return err
			}
			fmt.Printf("Switched active profile to %q (%s)\n", name, path)
			return nil
		},
	})

	profileCmd.AddCommand(&cobra.Command{
		Use:   "current",
		Short: "Print the active profile name",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			f, err := config.Load()
			if err != nil {
				return err
			}
			fmt.Println(f.CurrentName())
			return nil
		},
	})

	profileCmd.AddCommand(&cobra.Command{
		Use:   "remove <name>",
		Short: "Delete a profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			f, err := config.Load()
			if err != nil {
				return err
			}
			if !f.Remove(args[0]) {
				return fmt.Errorf("no profile named %q", args[0])
			}
			path, err := f.Save()
			if err != nil {
				return err
			}
			fmt.Printf("Removed profile %q (%s)\n", args[0], path)
			return nil
		},
	})

	rootCmd.AddCommand(profileCmd)
}
