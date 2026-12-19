package fields

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

// parseWithCobra registers defs on a fresh cobra command, parses args and gathers
// the flags the way a glazed command does.
func parseWithCobra(t *testing.T, defs *Definitions, args ...string) *FieldValues {
	t.Helper()
	cmd := &cobra.Command{Use: "test"}
	require.NoError(t, defs.AddFieldsToCobraCommand(cmd, ""))
	require.NoError(t, cmd.ParseFlags(args))
	ps, err := defs.GatherFlagsFromCobraCommand(cmd, false, false, "")
	require.NoError(t, err)
	return ps
}

func TestCobraStringArrayKeepsCommasAndQuotes(t *testing.T) {
	defs := NewDefinitions(WithDefinitionList([]*Definition{
		New("note", TypeStringArray, WithShortFlag("n")),
	}))
	ps := parseWithCobra(t, defs,
		"--note", "switched to a join, faster",
		"--note", `say "hi"`,
		"-n", `text="a, b"`,
	)
	require.Equal(t, []string{"switched to a join, faster", `say "hi"`, `text="a, b"`}, ps.GetValue("note"))

	cmd := &cobra.Command{Use: "test"}
	require.NoError(t, defs.AddFieldsToCobraCommand(cmd, ""))
	require.Equal(t, "stringArray", cmd.Flags().Lookup("note").Value.Type())
}

func TestCobraStringListStillSplitsAtCommas(t *testing.T) {
	defs := NewDefinitions(WithDefinitionList([]*Definition{
		New("names", TypeStringList),
	}))
	ps := parseWithCobra(t, defs, "--names", "a,b", "--names", "c")
	require.Equal(t, []string{"a", "b", "c"}, ps.GetValue("names"))

	cmd := &cobra.Command{Use: "test"}
	require.NoError(t, defs.AddFieldsToCobraCommand(cmd, ""))
	require.Equal(t, "stringSlice", cmd.Flags().Lookup("names").Value.Type())
}

func TestCobraKeyValueTakesOnePairPerOccurrence(t *testing.T) {
	defs := NewDefinitions(WithDefinitionList([]*Definition{
		New("set", TypeKeyValue),
	}))
	ps := parseWithCobra(t, defs,
		"--set", "text=a join, faster",
		"--set", "n:1",
		"--set", "labels=a:1,b:2",
		"--set", `quote=say "hi"`,
	)
	require.Equal(t, map[string]string{
		"text":   "a join, faster",
		"n":      "1",
		"labels": "a:1,b:2",
		"quote":  `say "hi"`,
	}, ps.GetValue("set"))

	cmd := &cobra.Command{Use: "test"}
	require.NoError(t, defs.AddFieldsToCobraCommand(cmd, ""))
	require.Equal(t, "stringArray", cmd.Flags().Lookup("set").Value.Type())
}

func TestCobraKeyValueEmptyFlagGivesEmptyMap(t *testing.T) {
	defs := NewDefinitions(WithDefinitionList([]*Definition{
		New("set", TypeKeyValue, WithDefault(map[string]string{"a": "1"})),
	}))
	ps := parseWithCobra(t, defs, "--set", "")
	require.Equal(t, map[string]string{}, ps.GetValue("set"))
}

func TestCobraDefaultsForStringArrayAndKeyValue(t *testing.T) {
	defs := NewDefinitions(WithDefinitionList([]*Definition{
		New("note", TypeStringArray, WithDefault([]string{"a, b", "c"})),
		New("set", TypeKeyValue, WithDefault(map[string]string{"k": "v, w"})),
	}))
	ps := parseWithCobra(t, defs)
	require.Equal(t, []string{"a, b", "c"}, ps.GetValue("note"))
	require.Equal(t, map[string]string{"k": "v, w"}, ps.GetValue("set"))

	// a default given as []interface{} (YAML, JSON) is accepted like a stringList default
	defs = NewDefinitions(WithDefinitionList([]*Definition{
		New("note", TypeStringArray, WithDefault([]interface{}{"x, y"})),
	}))
	ps = parseWithCobra(t, defs)
	require.Equal(t, []string{"x, y"}, ps.GetValue("note"))

	// a flag given replaces the default
	ps = parseWithCobra(t, defs, "--note", "z")
	require.Equal(t, []string{"z"}, ps.GetValue("note"))
}

func TestGatherArgumentsStringArray(t *testing.T) {
	defs := NewDefinitions(WithDefinitionList([]*Definition{
		{Name: "first", Type: TypeString, IsArgument: true, Required: true},
		{Name: "rest", Type: TypeStringArray, IsArgument: true},
	}))
	ps, err := defs.GatherArguments([]string{"x", "a, b", "c"}, false, false)
	require.NoError(t, err)
	require.Equal(t, "x", ps.GetValue("first"))
	require.Equal(t, []string{"a, b", "c"}, ps.GetValue("rest"))

	cmd := &cobra.Command{Use: "test"}
	require.NoError(t, defs.AddFieldsToCobraCommand(cmd, ""))
	require.Equal(t, "test <first> [rest...]", cmd.Use)
}

func TestSplitsAtCommas(t *testing.T) {
	for _, ty := range []Type{TypeStringList, TypeIntegerList, TypeFloatList, TypeChoiceList, TypeStringListFromFiles} {
		require.True(t, ty.SplitsAtCommas(), ty)
	}
	for _, ty := range []Type{TypeStringArray, TypeKeyValue, TypeString, TypeInteger, TypeBool} {
		require.False(t, ty.SplitsAtCommas(), ty)
	}
	require.True(t, TypeStringArray.IsList())
}

func TestRenderValues(t *testing.T) {
	got, err := RenderValues(TypeStringArray, []string{"a, b", "c"})
	require.NoError(t, err)
	require.Equal(t, []string{"a, b", "c"}, got)

	got, err = RenderValues(TypeKeyValue, map[string]string{"b": "x=y", "a": "1, 2"})
	require.NoError(t, err)
	require.Equal(t, []string{"a=1, 2", "b=x=y"}, got)

	got, err = RenderValues(TypeStringList, []string{"a", "b"})
	require.NoError(t, err)
	require.Equal(t, []string{"a,b"}, got)

	// what RenderValues produces parses back to the same value
	defs := NewDefinitions(WithDefinitionList([]*Definition{New("set", TypeKeyValue)}))
	args := []string{}
	for _, v := range []string{"a=1, 2", "b=x=y"} {
		args = append(args, "--set", v)
	}
	ps := parseWithCobra(t, defs, args...)
	require.Equal(t, map[string]string{"a": "1, 2", "b": "x=y"}, ps.GetValue("set"))
}

func TestCheckValueValidityStringArray(t *testing.T) {
	d := New("note", TypeStringArray)
	v, err := d.CheckValueValidity([]interface{}{"a, b"})
	require.NoError(t, err)
	require.Equal(t, []string{"a, b"}, v)

	_, err = d.CheckValueValidity(3)
	require.Error(t, err)
}

// Review of PR #648: an empty occurrence among others adds no pair (it failed with
// "Could not parse argument  as key=value pair"); alone it still clears the default.
func TestCobraKeyValueEmptyOccurrenceAmongOthers(t *testing.T) {
	defs := NewDefinitions(WithDefinitionList([]*Definition{
		New("set", TypeKeyValue, WithDefault(map[string]string{"a": "1"})),
	}))
	ps := parseWithCobra(t, defs, "--set", "", "--set", "b=2, 3")
	require.Equal(t, map[string]string{"b": "2, 3"}, ps.GetValue("set"))
	ps = parseWithCobra(t, defs, "--set", "", "--set", " ")
	require.Equal(t, map[string]string{}, ps.GetValue("set"))
}
