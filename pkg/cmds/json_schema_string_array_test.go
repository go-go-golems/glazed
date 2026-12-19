package cmds

import (
	"testing"

	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/stretchr/testify/require"
)

func TestJSONSchemaStringArray(t *testing.T) {
	prop, err := fieldTypeToJsonSchema(fields.New("note", fields.TypeStringArray))
	require.NoError(t, err)
	require.Equal(t, "array", prop.Type)
	require.Equal(t, "string", prop.Items.Type)
}
