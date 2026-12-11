package internal

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/JetBrains/youtrack-cli/api"
)

// AddAIFlags registers --ai-involvement and --ai-source on a command that writes text content.
func AddAIFlags(cmd *cobra.Command) {
	cmd.Flags().String("ai-involvement", "", "Label the text as AI-assisted (augmented) or AI-generated (full); YouTrack 2026.3+, the label cannot be removed")
	cmd.Flags().String("ai-source", "", "Name of the AI tool that produced the text, e.g. \"Claude Code\" (requires --ai-involvement)")
}

// AIMarkFromFlags reads the AI label flags; nil means no label was requested.
func AIMarkFromFlags(cmd *cobra.Command) (*api.AIMark, error) {
	involvement, _ := cmd.Flags().GetString("ai-involvement")
	source, _ := cmd.Flags().GetString("ai-source")
	return ParseAIMark(involvement, source)
}

// ParseAIMark validates the AI label flag values; both empty yields nil.
func ParseAIMark(involvement, source string) (*api.AIMark, error) {
	source = strings.TrimSpace(source)
	var id string
	switch {
	case involvement == "":
		if source != "" {
			return nil, fmt.Errorf("--ai-source requires --ai-involvement")
		}
		return nil, nil
	case strings.EqualFold(involvement, "augmented"):
		id = api.AIInvolvementAugmented
	case strings.EqualFold(involvement, "full"):
		id = api.AIInvolvementFull
	case strings.EqualFold(involvement, "none"):
		return nil, fmt.Errorf("--ai-involvement none is not supported: YouTrack cannot remove an AI label; omit the flag for content written without AI")
	default:
		return nil, fmt.Errorf("invalid --ai-involvement %q: use augmented or full", involvement)
	}
	return &api.AIMark{Involvement: &api.AIInvolvement{ID: id}, Source: source}, nil
}
