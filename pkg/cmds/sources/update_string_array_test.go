package sources

import (
	"testing"

	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/schema"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/stretchr/testify/require"
)

// A stringArray never splits at commas: an env var gives several items only as a JSON
// array. keyValue env values keep splitting at commas (an env var cannot repeat).
func TestUpdateFromEnvStringArrayAndKeyValue(t *testing.T) {
	section, err := schema.NewSection("cfg", "Config",
		schema.WithFields(
			fields.New("note", fields.TypeStringArray),
			fields.New("notes", fields.TypeStringArray),
			fields.New("empty", fields.TypeStringArray),
			fields.New("names", fields.TypeStringList),
			fields.New("labels", fields.TypeKeyValue),
		),
	)
	require.NoError(t, err)
	t.Setenv("APP_NOTE", "switched to a join, faster")
	t.Setenv("APP_NOTES", `["a, b", "say \"hi\""]`)
	t.Setenv("APP_EMPTY", "")
	t.Setenv("APP_NAMES", "a,b")
	t.Setenv("APP_LABELS", "k1:v1,k2:v2")

	parsed := values.New()
	require.NoError(t, Execute(schema.NewSchema(schema.WithSections(section)), parsed, FromEnv("APP", fields.WithSource("env"))))
	sv, ok := parsed.Get("cfg")
	require.True(t, ok)
	get := func(name string) interface{} {
		v, ok := sv.Fields.Get(name)
		require.True(t, ok, name)
		return v.Value
	}
	require.Equal(t, []string{"switched to a join, faster"}, get("note"))
	require.Equal(t, []string{"a, b", `say "hi"`}, get("notes"))
	require.Empty(t, get("empty")) // as for an empty stringList
	require.Equal(t, []string{"a", "b"}, get("names"))
	require.Equal(t, map[string]string{"k1": "v1", "k2": "v2"}, get("labels"))
}

func TestEnvStringArray(t *testing.T) {
	require.Equal(t, []string{"[not json"}, envStringArray("[not json"))
	require.Equal(t, []string{"a", "b"}, envStringArray(` ["a","b"] `))
	require.Equal(t, []string{}, envStringArray("  "))
}
