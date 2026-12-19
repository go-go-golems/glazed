package logging

import (
	"testing"

	"github.com/go-go-golems/logcopter/pkg/logcopter"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

// --log-area is a keyValue field (one pair per occurrence), and a log level never
// contains a comma, so the comma form keeps working on both logging paths.
func TestInitLoggerFromCobraAcceptsCommaSeparatedLogAreas(t *testing.T) {
	_ = logcopter.Package("app.commas.view")
	_ = logcopter.Package("app.commas.db")

	// the root command's own --log-area (a StringSlice)
	cmd := &cobra.Command{Use: "test"}
	require.NoError(t, AddLoggingSectionToRootCommand(cmd, "test"))
	require.NoError(t, cmd.ParseFlags([]string{"--log-area", "app.commas.view=debug,app.commas.db=warn"}))
	require.NoError(t, InitLoggerFromCobra(cmd))
	require.Equal(t, "debug", logcopter.EffectiveLevel("app.commas.view").String())
	require.Equal(t, "warn", logcopter.EffectiveLevel("app.commas.db").String())

	// the logging section's field, registered by glazed as a keyValue (a StringArray)
	section, err := NewLoggingSection()
	require.NoError(t, err)
	cmd = &cobra.Command{Use: "test"}
	require.NoError(t, section.GetDefinitions().AddFieldsToCobraCommand(cmd, ""))
	require.Equal(t, "stringArray", cmd.Flags().Lookup("log-area").Value.Type())
	require.NoError(t, cmd.ParseFlags([]string{"--log-area", "app.commas.view=info,app.commas.db=error", "--log-area", "app.commas.view:trace"}))
	require.NoError(t, InitLoggerFromCobra(cmd))
	require.Equal(t, "trace", logcopter.EffectiveLevel("app.commas.view").String())
	require.Equal(t, "error", logcopter.EffectiveLevel("app.commas.db").String())
}

func TestInitLoggerFromSettingsSplitsCommaJoinedAreaLevels(t *testing.T) {
	_ = logcopter.Package("app.decoded.view")
	_ = logcopter.Package("app.decoded.db")
	settings := DefaultLoggingSettings()
	// what decoding `--log-area app.decoded.view=trace,app.decoded.db=error` gives
	settings.LogAreas = map[string]string{"app.decoded.view": "trace,app.decoded.db=error"}
	require.NoError(t, InitLoggerFromSettings(settings))
	require.Equal(t, "trace", logcopter.EffectiveLevel("app.decoded.view").String())
	require.Equal(t, "error", logcopter.EffectiveLevel("app.decoded.db").String())
}

func TestSplitAreaLevels(t *testing.T) {
	got, err := splitAreaLevels(map[string]string{"a": "debug", "b": "info,c:warn"})
	require.NoError(t, err)
	require.Equal(t, map[string]string{"a": "debug", "b": "info", "c": "warn"}, got)

	_, err = splitAreaLevels(map[string]string{"b": "info,broken"})
	require.Error(t, err)
}
