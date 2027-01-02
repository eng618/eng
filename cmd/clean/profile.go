package clean

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/eng618/eng/internal/cleanup"
	"github.com/eng618/eng/internal/config"
	"github.com/eng618/eng/internal/log"
)

func profilePath(cmd *cobra.Command) string {
	path, _ := cmd.Flags().GetString("config")
	return path
}

func profileSelection(cmd *cobra.Command, name string) ([]string, error) {
	profiles, err := config.CleanupProfiles(profilePath(cmd))
	if err != nil {
		return nil, err
	}
	for _, p := range profiles {
		if name != "" && strings.EqualFold(p.Name, name) {
			if len(p.Only) == 0 {
				return nil, fmt.Errorf("cleanup profile %q has no cache IDs", name)
			}
			if err := cleanup.ValidateCacheIDs(p.Only); err != nil {
				return nil, err
			}
			return p.Only, nil
		}
	}
	return nil, fmt.Errorf("unknown cleanup profile %q (see eng clean profile list)", name)
}

func newProfileCommand() *cobra.Command {
	group := &cobra.Command{Use: "profile", Short: "Manage named developer cache selections"}
	save := &cobra.Command{
		Use: "save NAME --only IDs", Short: "Create or replace a cleanup profile without running cleanup",
		Long: `Save a comma-separated list of cache IDs in cleanup_profiles in the eng configuration.
Names are case-insensitive. Saving an existing name replaces its selection.
IDs are checked against the cache catalog. Availability is checked on the host at run time.`,
		Example: `  eng clean profile save daily --only npx,go-build
  eng clean --profile daily --dry-run`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ids, err := cmd.Flags().GetStringSlice("only")
			if err != nil {
				return err
			}
			if len(ids) == 0 {
				return fmt.Errorf("--only requires at least one cache ID")
			}
			if err := cleanup.ValidateCacheIDs(ids); err != nil {
				return err
			}
			if err := config.UpdateCleanupProfile(profilePath(cmd), args[0], ids); err != nil {
				return err
			}
			log.Success("Saved cleanup profile %s", args[0])
			return nil
		},
	}
	save.Flags().StringSlice("only", nil, "Comma-separated developer cache IDs")
	list := &cobra.Command{
		Use:   "list",
		Short: "List saved cleanup profiles and their cache IDs",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			profiles, err := config.CleanupProfiles(profilePath(cmd))
			if err != nil {
				return err
			}
			if len(profiles) == 0 {
				log.Message("No cleanup profiles saved. Use eng clean profile save NAME --only IDs.")
			}
			for _, p := range profiles {
				log.Message("%s  %s", p.Name, strings.Join(p.Only, ","))
			}
			return nil
		},
	}
	remove := &cobra.Command{
		Use:   "remove NAME",
		Short: "Remove a saved profile without clearing caches",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := config.UpdateCleanupProfile(profilePath(cmd), args[0], nil); err != nil {
				return err
			}
			log.Success("Removed cleanup profile %s", args[0])
			return nil
		},
	}
	group.AddCommand(save, list, remove)
	return group
}
