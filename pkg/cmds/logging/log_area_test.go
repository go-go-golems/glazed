package logging_test

import (
	"testing"

	"github.com/go-go-golems/glazed/pkg/cmds/logging"
	"github.com/go-go-golems/glazed/pkg/cmds/schema"
	"github.com/go-go-golems/glazed/pkg/cmds/sources"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/logcopter/pkg/logcopter"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

// decoded parses args through the logging section as a glazed command does
// (cobra flags → values → decoded settings).
func decoded(t *testing.T, args ...string) (*logging.LoggingSettings, error) {
	t.Helper()
	section, err := logging.NewLoggingSection()
	require.NoError(t, err)
	cmd := &cobra.Command{Use: "test"}
	require.NoError(t, section.GetDefinitions().AddFieldsToCobraCommand(cmd, ""))
	require.Equal(t, "stringArray", cmd.Flags().Lookup("log-area").Value.Type())
	require.NoError(t, cmd.ParseFlags(args))
	parsed := values.New()
	if err := sources.Execute(schema.NewSchema(schema.WithSections(section)), parsed, sources.FromCobra(cmd)); err != nil {
		return nil, err
	}
	return logging.GetLoggingSettings(parsed)
}

// --log-area is a keyValue flag like any other: one area=level per occurrence, the
// last occurrence for an area winning (PR #648 review: no comma form, so no order
// lost by splitting after the map is built).
func TestDecodedLogAreasOnePairPerOccurrenceLastWins(t *testing.T) {
	for i := 0; i < 20; i++ { // a map's iteration order varies; repeat to catch order bugs
		s, err := decoded(t, "--log-area", "app.view=debug", "--log-area", "app.db:warn", "--log-area", "app.db=error")
		require.NoError(t, err)
		require.Equal(t, map[string]string{"app.view": "debug", "app.db": "error"}, s.LogAreas)
	}
}

func TestLogAreaCommaFormIsRejectedOnBothPaths(t *testing.T) {
	// decoded path: the pair parses (level "debug,app.db=warn"), applying it fails
	s, err := decoded(t, "--log-area", "app.view=debug,app.db=warn")
	require.NoError(t, err)
	err = logging.InitLoggerFromSettings(s)
	require.ErrorContains(t, err, "repeat the flag")

	// direct path: the root command's own --log-area
	cmd := &cobra.Command{Use: "test"}
	require.NoError(t, logging.AddLoggingSectionToRootCommand(cmd, "test"))
	require.NoError(t, cmd.ParseFlags([]string{"--log-area", "app.view=debug,app.db=warn"}))
	require.ErrorContains(t, logging.InitLoggerFromCobra(cmd), "repeat the flag")
}

func TestLogAreasApplyOnBothPaths(t *testing.T) {
	_ = logcopter.Package("app.areas.view")
	_ = logcopter.Package("app.areas.db")

	s, err := decoded(t, "--log-area", "app.areas.view=trace", "--log-area", "app.areas.db=warn", "--log-area", "app.areas.db=error")
	require.NoError(t, err)
	require.NoError(t, logging.InitLoggerFromSettings(s))
	require.Equal(t, "trace", logcopter.EffectiveLevel("app.areas.view").String())
	require.Equal(t, "error", logcopter.EffectiveLevel("app.areas.db").String())

	cmd := &cobra.Command{Use: "test"}
	require.NoError(t, logging.AddLoggingSectionToRootCommand(cmd, "test"))
	require.NoError(t, cmd.ParseFlags([]string{"--log-area", "app.areas.view=debug", "--log-area", "app.areas.db:warn"}))
	require.NoError(t, logging.InitLoggerFromCobra(cmd))
	require.Equal(t, "debug", logcopter.EffectiveLevel("app.areas.view").String())
	require.Equal(t, "warn", logcopter.EffectiveLevel("app.areas.db").String())
}

func TestParseAreaOverrides(t *testing.T) {
	got, err := logging.ParseAreaOverrides([]string{"a=debug", "", "b:info", "a=warn"})
	require.NoError(t, err)
	require.Equal(t, map[string]string{"a": "warn", "b": "info"}, got)

	_, err = logging.ParseAreaOverrides([]string{"broken"})
	require.ErrorContains(t, err, "expected area=level")
	_, err = logging.ParseAreaOverrides([]string{"a=debug,b=warn"})
	require.ErrorContains(t, err, "repeat the flag")
}
