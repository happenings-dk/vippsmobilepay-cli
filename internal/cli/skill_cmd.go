package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/happenings-dk/vippsmobilepay-cli/internal/skill"
)

func init() {
	skillCmd := &cobra.Command{
		Use:   "skill",
		Short: "Manage the vippsmobilepay-cli agent skill in your coding agents",
		Long: `Install, update, or remove the vippsmobilepay-cli skill across the coding agents
found on this machine (Claude Code, Codex, Gemini, and a canonical mirror).

The skill is embedded in the binary, so 'vipps skill install' needs no repo or
network. 'vipps update' refreshes it automatically.`,
	}

	skillCmd.AddCommand(&cobra.Command{
		Use:   "install",
		Short: "Install/update the skill in all detected agents",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths, err := skill.Install()
			if err != nil {
				return err
			}
			reportSkillPaths(cmd, "installed", paths)
			return nil
		},
	})

	skillCmd.AddCommand(&cobra.Command{
		Use:   "uninstall",
		Short: "Remove the skill from all detected agents",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths, err := skill.Uninstall()
			if err != nil {
				return err
			}
			reportSkillPaths(cmd, "cleaned", paths)
			return nil
		},
	})

	skillCmd.AddCommand(&cobra.Command{
		Use:   "show",
		Short: "Print the embedded skill markdown",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			cmd.Print(skill.Content())
		},
	})

	rootCmd.AddCommand(skillCmd)
}

func reportSkillPaths(cmd *cobra.Command, verb string, paths []string) {
	if len(paths) == 0 {
		fmt.Fprintln(os.Stderr, "No coding agents detected (looked for ~/.claude, ~/.codex, ~/.gemini, ~/.agents).")
		return
	}
	for _, p := range paths {
		cmd.Printf("  %s %s\n", verb, p)
	}
}

// refreshSkill re-installs the embedded skill, best-effort. Used after updates.
func refreshSkill() {
	paths, err := skill.Install()
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: skill refresh failed: %v\n", err)
		return
	}
	if len(paths) > 0 {
		fmt.Printf("Refreshed vippsmobilepay-cli skill in %d agent location(s).\n", len(paths))
	}
}
