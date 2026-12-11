package issue

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/JetBrains/youtrack-cli/api"
	"github.com/JetBrains/youtrack-cli/internal"
	"github.com/JetBrains/youtrack-cli/internal/output"
)

func newIssueUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <issueId>",
		Short: "Update issue summary or description",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			summary, _ := cmd.Flags().GetString("summary")
			description, descriptionSet, err := internal.TextFromFlags(cmd, "description", "description-file")
			if err != nil {
				return err
			}

			ai, err := internal.AIMarkFromFlags(cmd)
			if err != nil {
				return err
			}

			if !cmd.Flags().Changed("summary") && !descriptionSet && ai == nil {
				return fmt.Errorf("at least one of --summary, --description, --description-file or --ai-involvement must be provided")
			}
			req := api.UpdateIssueRequest{AIMark: ai}
			if cmd.Flags().Changed("summary") {
				req.Summary = &summary
			}
			if descriptionSet {
				req.Description = &description
			}

			client, err := internal.GetClient(cmd)
			if err != nil {
				return err
			}
			issue, err := client.UpdateIssue(args[0], req)
			if err != nil {
				return err
			}
			output.WarnIfUnlabeled(cmd, ai, issue.AIMark)
			return output.Print(cmd, issue)
		},
	}
	cmd.Flags().String("summary", "", "New summary")
	cmd.Flags().String("description", "", "New description (an empty string clears it)")
	internal.AddTextFileFlag(cmd, "description", "description-file", "the new description")
	internal.AddAIFlags(cmd)
	return cmd
}
