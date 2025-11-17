package export

import (
	"fmt"
	"sort"
	"strings"

	openfgav1 "github.com/openfga/api/proto/openfga/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"gopkg.in/yaml.v3"
)

// ToDSL converts an AuthorizationModel to OpenFGA DSL format
func ToDSL(model *openfgav1.AuthorizationModel) (string, error) {
	var sb strings.Builder

	// Write model header with schema version and ID
	sb.WriteString("model")
	if model.SchemaVersion != "" {
		sb.WriteString(fmt.Sprintf("\n  schema %s", model.SchemaVersion))
	}
	if model.Id != "" {
		sb.WriteString(fmt.Sprintf("\n  id %s", model.Id))
	}
	sb.WriteString("\n\n")

	// Write type definitions
	typeDefs := model.TypeDefinitions
	// Sort type definitions for consistent output
	sort.Slice(typeDefs, func(i, j int) bool {
		return typeDefs[i].Type < typeDefs[j].Type
	})

	for _, typeDef := range typeDefs {
		sb.WriteString(fmt.Sprintf("type %s", typeDef.Type))
		if len(typeDef.Relations) > 0 {
			sb.WriteString("\n  relations")

			// Sort relations for consistent output
			relationNames := make([]string, 0, len(typeDef.Relations))
			for name := range typeDef.Relations {
				relationNames = append(relationNames, name)
			}
			sort.Strings(relationNames)

			for _, name := range relationNames {
				userset := typeDef.Relations[name]
				dsl, err := usersetToDSL(userset)
				if err != nil {
					return "", err
				}
				sb.WriteString(fmt.Sprintf("\n    define %s: %s", name, dsl))
			}
		}
		sb.WriteString("\n\n")
	}

	// Write conditions if any
	if len(model.Conditions) > 0 {
		// Sort conditions for consistent output
		conditionNames := make([]string, 0, len(model.Conditions))
		for name := range model.Conditions {
			conditionNames = append(conditionNames, name)
		}
		sort.Strings(conditionNames)

		for _, name := range conditionNames {
			condition := model.Conditions[name]
			if condition == nil {
				continue
			}

			// Write condition signature
		sb.WriteString(fmt.Sprintf("condition %s(", name))

			// Write parameters
			paramNames := make([]string, 0, len(condition.Parameters))
			for pName := range condition.Parameters {
				paramNames = append(paramNames, pName)
			}
			sort.Strings(paramNames)

			for i, pName := range paramNames {
				pType := condition.Parameters[pName]
				if pType == nil {
					continue
				}
				sb.WriteString(fmt.Sprintf("%s: %s", pName, conditionParamTypeToString(pType.TypeName)))
				if i < len(paramNames)-1 {
					sb.WriteString(", ")
				}
			}
			sb.WriteString(fmt.Sprintf(") {\n    %s\n}", condition.Expression))
		}
		sb.WriteString("\n")
	}

	return strings.TrimSpace(sb.String()), nil
}

// ToJSON converts an AuthorizationModel to JSON format
func ToJSON(model *openfgav1.AuthorizationModel) (string, error) {
	marshaler := protojson.MarshalOptions{
		Indent:          "  ",
		UseProtoNames:   true,
		UseEnumNumbers:  false,
		AllowPartial:    false,
		Multiline:       true,
		EmitUnpopulated: false,
	}
	data, err := marshaler.Marshal(model)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ToYAML converts an AuthorizationModel to YAML format
func ToYAML(model *openfgav1.AuthorizationModel) (string, error) {
	// First marshal to JSON
	jsonBytes, err := protojson.Marshal(model)
	if err != nil {
		return "", err
	}

	// Convert JSON to YAML
	var jsonObj interface{}
	if err := yaml.Unmarshal(jsonBytes, &jsonObj); err != nil {
		return "", err
	}

	yamlBytes, err := yaml.Marshal(jsonObj)
	if err != nil {
		return "", err
	}

	return string(yamlBytes), nil
}

// usersetToDSL recursively converts a Userset to DSL string
func usersetToDSL(userset *openfgav1.Userset) (string, error) {
	if userset == nil {
		return "", fmt.Errorf("nil userset")
	}

	switch u := userset.Userset.(type) {
	case *openfgav1.Userset_This:
		return "[user]", nil
	
	case *openfgav1.Userset_Union:
		return unionToDSL(u.Union)
	
	case *openfgav1.Userset_Intersection:
		return intersectionToDSL(u.Intersection)
	
	case *openfgav1.Userset_Difference:
		return differenceToDSL(u.Difference)
	
	case *openfgav1.Userset_TupleToUserset:
		return tupleToUsersetToDSL(u.TupleToUserset)
	
	case *openfgav1.Userset_ComputedUserset:
		return u.ComputedUserset.Relation, nil
	
	default:
		return "", fmt.Errorf("unsupported userset type: %T", u)
	}
}

// differenceToDSL converts a Difference to DSL string
func differenceToDSL(difference *openfgav1.Difference) (string, error) {
	if difference == nil || difference.GetBase() == nil || difference.GetSubtract() == nil {
		return "", fmt.Errorf("invalid difference: must have both base and subtract usersets")
	}

	base, err := usersetToDSL(difference.GetBase())
	if err != nil {
		return "", err
	}

	except, err := usersetToDSL(difference.GetSubtract())
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s but not %s", base, except), nil
}

// unionToDSL converts a Union to DSL string
func unionToDSL(union *openfgav1.Usersets) (string, error) {
	if union == nil || len(union.GetChild()) == 0 {
		return "", fmt.Errorf("empty union")
	}

	parts := make([]string, len(union.GetChild()))
	for i, u := range union.GetChild() {
		var err error
		parts[i], err = usersetToDSL(u)
		if err != nil {
			return "", err
		}
	}

	return strings.Join(parts, " or "), nil
}

// intersectionToDSL converts an Intersection to DSL string
func intersectionToDSL(intersection *openfgav1.Usersets) (string, error) {
	if intersection == nil || len(intersection.GetChild()) == 0 {
		return "", fmt.Errorf("empty intersection")
	}

	parts := make([]string, len(intersection.GetChild()))
	for i, u := range intersection.GetChild() {
		var err error
		parts[i], err = usersetToDSL(u)
		if err != nil {
			return "", err
		}
	}

	return strings.Join(parts, " and "), nil
}

// tupleToUsersetToDSL converts a TupleToUserset to DSL string
func tupleToUsersetToDSL(ttu *openfgav1.TupleToUserset) (string, error) {
	if ttu == nil || ttu.GetTupleset() == nil || ttu.GetComputedUserset() == nil {
		return "", fmt.Errorf("invalid tuple_to_userset")
	}

	return fmt.Sprintf("%s from %s", ttu.GetComputedUserset().Relation, ttu.GetTupleset().Relation), nil
}

// conditionParamTypeToString converts a ConditionParamType to its string representation
func conditionParamTypeToString(paramType openfgav1.ConditionParamTypeRef_TypeName) string {
	switch paramType {
	case openfgav1.ConditionParamTypeRef_TYPE_NAME_STRING:
		return "string"
	case openfgav1.ConditionParamTypeRef_TYPE_NAME_BOOL:
		return "bool"
	default:
		return "unknown"
	}
}