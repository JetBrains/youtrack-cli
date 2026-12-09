package api_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/JetBrains/youtrack-cli/api"
)

func TestCmd_SettingsView(t *testing.T) {
	settings := runJSON[api.GlobalSettings](t, "settings", "view", "--format", "json")
	require.NotNil(t, settings.SystemSettings)
	// baseUrl and maxUploadFileSize live on systemSettings, not on GlobalSettings itself.
	assert.NotEmpty(t, settings.SystemSettings.BaseURL)
	assert.Positive(t, settings.SystemSettings.MaxUploadFileSize)
}

func TestCmd_SettingsFeatureList(t *testing.T) {
	flags := runJSON[[]api.FeatureFlag](t, "settings", "feature", "list", "--format", "json")
	require.NotEmpty(t, flags)
	for _, f := range flags {
		assert.NotEmpty(t, f.ID)
	}

	// The set of flags depends on the instance version, so pick a named flag from the list itself.
	var target *api.FeatureFlag
	for i := range flags {
		if utf8.RuneCountInString(flags[i].DisplayName) >= 4 {
			target = &flags[i]
			break
		}
	}
	require.NotNil(t, target, "no feature flag with a display name to query by")

	// A middle part of the name in upper case checks substring matching that ignores case.
	name := []rune(target.DisplayName)
	part := strings.ToUpper(string(name[1 : len(name)-1]))
	found := runJSON[[]api.FeatureFlag](t, "settings", "feature", "list", "--query", part, "--format", "json")
	ids := make([]string, 0, len(found))
	for _, f := range found {
		ids = append(ids, f.ID)
	}
	assert.Contains(t, ids, target.ID)
}
