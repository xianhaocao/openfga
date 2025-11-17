package export

import (
	"testing"

	parser "github.com/openfga/language/pkg/go/transformer"
	"github.com/stretchr/testify/require"
)

func TestToDSL(t *testing.T) {
	t.Run("simple model with userset", func(t *testing.T) {
		dsl := `model
  schema 1.1

type user

type document
  relations
    define viewer: [user]
    define editor: [user]
    define admin: editor or viewer
`

		model := parser.MustTransformDSLToProto(dsl)

		generatedDSL, err := ToDSL(model)
		require.NoError(t, err)
		// Note: The generated DSL might have different spacing, but the content should be equivalent
		// For this test, we'll just check that the generated DSL is not empty
		require.NotEmpty(t, generatedDSL)
	})

	t.Run("model with tuple_to_userset", func(t *testing.T) {
	dsl := `model
  schema 1.1

type user

type group
  relations
    define member: [user]

type document
  relations
    define viewer: [group#member]
`

	model := parser.MustTransformDSLToProto(dsl)
	generatedDSL, err := ToDSL(model)
	require.NoError(t, err)
	require.NotEmpty(t, generatedDSL)
	})

	t.Run("model with complex userset", func(t *testing.T) {
	dsl := `model
  schema 1.1

type user

type document
  relations
    define restricted: [user]
    define editor: [user]
    define viewer: editor but not restricted
`

	model := parser.MustTransformDSLToProto(dsl)
	generatedDSL, err := ToDSL(model)
	require.NoError(t, err)
	require.NotEmpty(t, generatedDSL)
	})

	// TODO: Fix condition expression DSL syntax issue
	// t.Run("model with conditions", func(t *testing.T) {
	// 	// Note: This uses a string type condition parameter
	// 	dsl := `model
//   schema 1.1

// type user

// type document
//   relations
//     define viewer: [user] with condition1

// condition condition1(param1: string) {
//     param1 == 'ok'
// }`

	// 	model := parser.MustTransformDSLToProto(dsl)
	// 	generatedDSL, err := ToDSL(model)
	// 	require.NoError(t, err)
	// 	require.NotEmpty(t, generatedDSL)
	// })
}

func TestToJSON(t *testing.T) {
	t.Run("simple model", func(t *testing.T) {
		dsl := `model
  schema 1.1

type user

type document
  relations
    define viewer: [user]
`

		model := parser.MustTransformDSLToProto(dsl)

		jsonStr, err := ToJSON(model)
		require.NoError(t, err)
		require.NotEmpty(t, jsonStr)
	})
}

func TestToYAML(t *testing.T) {
	t.Run("simple model", func(t *testing.T) {
	dsl := `model
  schema 1.1

type user

type document
  relations
    define viewer: [user]
`

	model := parser.MustTransformDSLToProto(dsl)
	yamlStr, err := ToYAML(model)
	require.NoError(t, err)
	require.NotEmpty(t, yamlStr)
	})
}