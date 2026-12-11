package api_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/JetBrains/youtrack-cli/api"
)

// requireAILabel reads the AI label of the entity at path straight from the server.
func requireAILabel(t *testing.T, c *api.Client, path, wantID, wantSource string) {
	t.Helper()
	var got api.AIMark
	require.NoError(t, c.Get(path+"?fields=aiInvolvement(id),aiSource", &got))
	require.NotNil(t, got.Involvement, "server returned no aiInvolvement for %s", path)
	assert.Equal(t, wantID, got.Involvement.ID, path)
	assert.Equal(t, wantSource, got.Source, path)
}

// runLabeled runs a write command and asserts it printed no unsupported-server warning.
func runLabeled[T any](t *testing.T, args ...string) T {
	t.Helper()
	stdout, stderr := runCmdStderr(t, append(args, "--format", "json")...)
	assert.NotContains(t, stderr, "does not support AI involvement labels")
	var result T
	require.NoError(t, json.Unmarshal([]byte(stdout), &result), "command output: %s", stdout)
	return result
}

func TestCmd_AIInvolvementIssue(t *testing.T) {
	c := newTestClient(t)
	proj := createTempProject(t, c)

	issue := runLabeled[api.Issue](t, "issue", "create", "--project", proj.ShortName, "--summary", "ai issue",
		"--ai-involvement", "full", "--ai-source", "Claude Code")
	t.Cleanup(func() { _ = c.DeleteIssue(issue.IDReadable) })
	require.NotNil(t, issue.AIMark, "create output lacks the AI label")
	requireAILabel(t, c, "/api/issues/"+issue.IDReadable, api.AIInvolvementFull, "Claude Code")

	runLabeled[api.Issue](t, "issue", "update", issue.IDReadable, "--ai-involvement", "Augmented")
	requireAILabel(t, c, "/api/issues/"+issue.IDReadable, api.AIInvolvementAugmented, "Claude Code")

	comment := runLabeled[api.Comment](t, "issue", "comment", "create", issue.IDReadable, "--text", "ai comment",
		"--ai-involvement", "full", "--ai-source", "agent")
	commentPath := "/api/issues/" + issue.IDReadable + "/comments/" + comment.ID
	requireAILabel(t, c, commentPath, api.AIInvolvementFull, "agent")

	runLabeled[api.Comment](t, "issue", "comment", "update", issue.IDReadable, comment.ID, "--text", "edited", "--ai-involvement", "augmented")
	requireAILabel(t, c, commentPath, api.AIInvolvementAugmented, "agent")
}

func TestCmd_AIInvolvementUnlabeledByDefault(t *testing.T) {
	c := newTestClient(t)
	proj := createTempProject(t, c)

	issue := runJSON[api.Issue](t, "issue", "create", "--project", proj.ShortName, "--summary", "human issue", "--format", "json")
	t.Cleanup(func() { _ = c.DeleteIssue(issue.IDReadable) })
	assert.Nil(t, issue.AIMark, "unlabeled create must not request or print the AI label")
	requireAILabel(t, c, "/api/issues/"+issue.IDReadable, "None", "")
}

func TestCmd_AIInvolvementDraft(t *testing.T) {
	c := newTestClient(t)
	proj := createTempProject(t, c)

	draft := runLabeled[api.IssueDraft](t, "issue", "draft", "create", "--project", proj.ShortName, "--summary", "ai draft",
		"--ai-involvement", "augmented")
	t.Cleanup(func() { _ = c.DeleteDraft(draft.ID) })
	draftPath := "/api/users/me/drafts/" + draft.ID
	requireAILabel(t, c, draftPath, api.AIInvolvementAugmented, "")

	runLabeled[api.IssueDraft](t, "issue", "draft", "update", draft.ID, "--ai-involvement", "full", "--ai-source", "agent")
	requireAILabel(t, c, draftPath, api.AIInvolvementFull, "agent")
}

func TestCmd_AIInvolvementArticle(t *testing.T) {
	c := newTestClient(t)
	proj := createTempProject(t, c)

	article := runLabeled[api.Article](t, "article", "create", "--project", proj.ShortName, "--summary", "ai article",
		"--content", "generated", "--ai-involvement", "full", "--ai-source", "Claude Code")
	t.Cleanup(func() { _ = c.DeleteArticle(article.IDReadable) })
	require.NotNil(t, article.AIMark, "create output lacks the AI label")
	articlePath := "/api/articles/" + article.IDReadable
	requireAILabel(t, c, articlePath, api.AIInvolvementFull, "Claude Code")

	runLabeled[api.Article](t, "article", "update", article.IDReadable, "--content", "edited", "--ai-involvement", "augmented")
	requireAILabel(t, c, articlePath, api.AIInvolvementAugmented, "Claude Code")

	comment := runLabeled[api.Comment](t, "article", "comment", "create", article.IDReadable, "--text", "ai comment",
		"--ai-involvement", "full")
	commentPath := articlePath + "/comments/" + comment.ID
	requireAILabel(t, c, commentPath, api.AIInvolvementFull, "")

	runLabeled[api.Comment](t, "article", "comment", "update", article.IDReadable, comment.ID, "--text", "edited",
		"--ai-involvement", "augmented", "--ai-source", "agent")
	requireAILabel(t, c, commentPath, api.AIInvolvementAugmented, "agent")
}

func TestCmd_AIInvolvementValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"source without involvement", []string{"--ai-source", "agent"}, "--ai-source requires --ai-involvement"},
		{"none", []string{"--ai-involvement", "none"}, "cannot remove an AI label"},
		{"unknown value", []string{"--ai-involvement", "partial"}, "use augmented or full"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The project does not exist: validation must fail before any request.
			args := append([]string{"issue", "create", "--project", "NOSUCHPROJECT", "--summary", "x"}, tc.args...)
			assert.Contains(t, runCmdExpectError(t, args...), tc.want)
		})
	}
}
