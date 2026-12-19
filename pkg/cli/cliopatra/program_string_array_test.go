package cliopatra

import (
	"testing"

	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/stretchr/testify/require"
)

// stringArray and keyValue values take one flag occurrence per item, so a rendered
// command line keeps commas inside values.
func TestComputeArgsRendersOneOccurrencePerItem(t *testing.T) {
	p := &Program{
		Name: "x",
		Flags: []*Field{
			{Name: "note", Type: fields.TypeStringArray, Value: []string{"a, b", "c"}},
			{Name: "set", Type: fields.TypeKeyValue, Value: map[string]string{"k": "v, w", "a": "1"}},
			{Name: "names", Type: fields.TypeStringList, Value: []string{"a", "b"}},
		},
		Args: []*Field{
			{Name: "rest", Type: fields.TypeStringArray, Value: []string{"one, two", "three"}, IsArgument: true},
		},
	}
	args, err := p.ComputeArgs(fields.NewFieldValues())
	require.NoError(t, err)
	require.Equal(t, []string{
		"--note", "a, b", "--note", "c",
		"--set", "a=1", "--set", "k=v, w",
		"--names", "a,b",
		"one, two", "three",
	}, args)
}
