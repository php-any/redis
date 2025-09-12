package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFieldSchemaClass() data.ClassStmt {
	return &FieldSchemaClass{
		source: nil,
	}
}

func NewFieldSchemaClassFrom(source *v9src.FieldSchema) data.ClassStmt {
	return &FieldSchemaClass{
		source: source,
	}
}

type FieldSchemaClass struct {
	node.Node
	source *v9src.FieldSchema
}

func (s *FieldSchemaClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFieldSchemaClassFrom(&v9src.FieldSchema{}), ctx.CreateBaseContext()), nil
}

func (s *FieldSchemaClass) GetName() string         { return "redis\\FieldSchema" }
func (s *FieldSchemaClass) GetExtend() *string      { return nil }
func (s *FieldSchemaClass) GetImplements() []string { return nil }
func (s *FieldSchemaClass) AsString() string        { return "FieldSchema{}" }
func (s *FieldSchemaClass) GetSource() any          { return s.source }
func (s *FieldSchemaClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FieldSchemaClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FieldSchemaClass) GetConstruct() data.Method { return nil }

func (s *FieldSchemaClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "FieldName":
		return node.NewProperty(nil, "FieldName", "public", true, data.NewAnyValue(s.source.FieldName)), true
	case "As":
		return node.NewProperty(nil, "As", "public", true, data.NewAnyValue(s.source.As)), true
	case "FieldType":
		return node.NewProperty(nil, "FieldType", "public", true, data.NewAnyValue(s.source.FieldType)), true
	case "Sortable":
		return node.NewProperty(nil, "Sortable", "public", true, data.NewAnyValue(s.source.Sortable)), true
	case "UNF":
		return node.NewProperty(nil, "UNF", "public", true, data.NewAnyValue(s.source.UNF)), true
	case "NoStem":
		return node.NewProperty(nil, "NoStem", "public", true, data.NewAnyValue(s.source.NoStem)), true
	case "NoIndex":
		return node.NewProperty(nil, "NoIndex", "public", true, data.NewAnyValue(s.source.NoIndex)), true
	case "PhoneticMatcher":
		return node.NewProperty(nil, "PhoneticMatcher", "public", true, data.NewAnyValue(s.source.PhoneticMatcher)), true
	case "Weight":
		return node.NewProperty(nil, "Weight", "public", true, data.NewAnyValue(s.source.Weight)), true
	case "Separator":
		return node.NewProperty(nil, "Separator", "public", true, data.NewAnyValue(s.source.Separator)), true
	case "CaseSensitive":
		return node.NewProperty(nil, "CaseSensitive", "public", true, data.NewAnyValue(s.source.CaseSensitive)), true
	case "WithSuffixtrie":
		return node.NewProperty(nil, "WithSuffixtrie", "public", true, data.NewAnyValue(s.source.WithSuffixtrie)), true
	case "VectorArgs":
		return node.NewProperty(nil, "VectorArgs", "public", true, data.NewAnyValue(s.source.VectorArgs)), true
	case "GeoShapeFieldType":
		return node.NewProperty(nil, "GeoShapeFieldType", "public", true, data.NewAnyValue(s.source.GeoShapeFieldType)), true
	case "IndexEmpty":
		return node.NewProperty(nil, "IndexEmpty", "public", true, data.NewAnyValue(s.source.IndexEmpty)), true
	case "IndexMissing":
		return node.NewProperty(nil, "IndexMissing", "public", true, data.NewAnyValue(s.source.IndexMissing)), true
	}
	return nil, false
}

func (s *FieldSchemaClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"FieldName":         node.NewProperty(nil, "FieldName", "public", true, data.NewAnyValue(nil)),
		"As":                node.NewProperty(nil, "As", "public", true, data.NewAnyValue(nil)),
		"FieldType":         node.NewProperty(nil, "FieldType", "public", true, data.NewAnyValue(nil)),
		"Sortable":          node.NewProperty(nil, "Sortable", "public", true, data.NewAnyValue(nil)),
		"UNF":               node.NewProperty(nil, "UNF", "public", true, data.NewAnyValue(nil)),
		"NoStem":            node.NewProperty(nil, "NoStem", "public", true, data.NewAnyValue(nil)),
		"NoIndex":           node.NewProperty(nil, "NoIndex", "public", true, data.NewAnyValue(nil)),
		"PhoneticMatcher":   node.NewProperty(nil, "PhoneticMatcher", "public", true, data.NewAnyValue(nil)),
		"Weight":            node.NewProperty(nil, "Weight", "public", true, data.NewAnyValue(nil)),
		"Separator":         node.NewProperty(nil, "Separator", "public", true, data.NewAnyValue(nil)),
		"CaseSensitive":     node.NewProperty(nil, "CaseSensitive", "public", true, data.NewAnyValue(nil)),
		"WithSuffixtrie":    node.NewProperty(nil, "WithSuffixtrie", "public", true, data.NewAnyValue(nil)),
		"VectorArgs":        node.NewProperty(nil, "VectorArgs", "public", true, data.NewAnyValue(nil)),
		"GeoShapeFieldType": node.NewProperty(nil, "GeoShapeFieldType", "public", true, data.NewAnyValue(nil)),
		"IndexEmpty":        node.NewProperty(nil, "IndexEmpty", "public", true, data.NewAnyValue(nil)),
		"IndexMissing":      node.NewProperty(nil, "IndexMissing", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FieldSchemaClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "FieldName":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.FieldName = val
		return nil
	case "As":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.As = val
		return nil
	case "FieldType":
		val, err := utils.Convert[v9src.SearchFieldType](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.FieldType = val
		return nil
	case "Sortable":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Sortable = val
		return nil
	case "UNF":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.UNF = val
		return nil
	case "NoStem":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NoStem = val
		return nil
	case "NoIndex":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NoIndex = val
		return nil
	case "PhoneticMatcher":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.PhoneticMatcher = val
		return nil
	case "Weight":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Weight = val
		return nil
	case "Separator":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Separator = val
		return nil
	case "CaseSensitive":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.CaseSensitive = val
		return nil
	case "WithSuffixtrie":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WithSuffixtrie = val
		return nil
	case "VectorArgs":
		val, err := utils.Convert[v9src.FTVectorArgs](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		converted := new(v9src.FTVectorArgs)
		*converted = val
		s.source.VectorArgs = converted
		return nil
	case "GeoShapeFieldType":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.GeoShapeFieldType = val
		return nil
	case "IndexEmpty":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.IndexEmpty = val
		return nil
	case "IndexMissing":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.IndexMissing = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
