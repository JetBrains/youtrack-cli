package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/JetBrains/youtrack-cli/api"
	"github.com/JetBrains/youtrack-cli/internal"
	"github.com/JetBrains/youtrack-cli/internal/output"
)

func newSettingsCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "settings", Short: "Manage instance settings"}
	internal.RequireSubcommand(cmd)
	cmd.AddCommand(
		newSettingsViewCmd(),
		newSettingsFeatureCmd(),
	)
	return cmd
}

func newSettingsViewCmd() *cobra.Command {
	return &cobra.Command{
		Use: "view", Aliases: []string{"get"}, Short: "View global settings",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := internal.GetClient(cmd)
			if err != nil {
				return err
			}
			s, err := client.GetGlobalSettings()
			if err != nil {
				return err
			}
			return output.Print(cmd, s)
		},
	}
}

func newSettingsFeatureCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "feature", Short: "Enable or disable a feature flag",
		Long: "Enable or disable a YouTrack feature flag by its ID.\n" +
			"Get the flag ID from `youtrack settings feature list`.\n" +
			"For a per-group flag (global: false), --enabled=true enables it for the All Users group.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			name, _ := cmd.Flags().GetString("name")
			enabled, _ := cmd.Flags().GetBool("enabled")
			verb := "Enable"
			if !enabled {
				verb = "Disable"
			}
			if abort, err := internal.ConfirmOrAbort(cmd, fmt.Sprintf(
				"%s feature flag %s?", verb, name)); abort {
				return err
			}
			client, err := internal.GetClient(cmd)
			if err != nil {
				return err
			}
			return client.EnableFeatureFlag(name, enabled)
		},
	}
	cmd.Flags().String("name", "", "Feature flag ID (required)")
	cmd.Flags().Bool("enabled", true, "Enable or disable")
	cmd.Flags().Bool("force", false, "Skip the confirmation prompt")
	internal.MustMarkRequired(cmd, "name")
	cmd.AddCommand(newSettingsFeatureListCmd())
	return cmd
}

func newSettingsFeatureListCmd() *cobra.Command {
	var query string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List feature flags available on the instance",
		Long: "List the feature flags available on the instance, with their IDs, names, state, and groups.\n" +
			"Pass --query to keep flags whose ID, name, or description contains the text (case-insensitive).\n" +
			"Use --json for every field, including the description and the groups a flag can be enabled for.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := internal.GetClient(cmd)
			if err != nil {
				return err
			}
			flags, err := client.ListFeatureFlags()
			if err != nil {
				return err
			}
			return output.Print(cmd, filterFeatureFlags(flags, query))
		},
	}
	cmd.Flags().StringVar(&query, "query", "", "Keep flags whose ID, name, or description contains this text (case-insensitive)")
	return cmd
}

// filterFeatureFlags keeps flags whose ID, display name, or description contains query, ignoring case.
func filterFeatureFlags(flags []api.FeatureFlag, query string) []api.FeatureFlag {
	q := strings.ToLower(strings.TrimSpace(query))
	result := make([]api.FeatureFlag, 0, len(flags))
	for _, f := range flags {
		if q == "" || strings.Contains(strings.ToLower(f.ID), q) ||
			strings.Contains(strings.ToLower(f.DisplayName), q) ||
			strings.Contains(strings.ToLower(f.Description), q) {
			result = append(result, f)
		}
	}
	return result
}
