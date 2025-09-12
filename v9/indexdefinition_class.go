package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewIndexDefinitionClass() data.ClassStmt {
	return &IndexDefinitionClass{
		source: nil,
	}
}

func NewIndexDefinitionClassFrom(source *v9src.IndexDefinition) data.ClassStmt {
	return &IndexDefinitionClass{
		source: source,
	}
}

type IndexDefinitionClass struct {
	node.Node
	source *v9src.IndexDefinition
}

func (s *IndexDefinitionClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewIndexDefinitionClassFrom(&v9src.IndexDefinition{}), ctx.CreateBaseContext()), nil
}

func (s *IndexDefinitionClass) GetName() string         { return "redis\\IndexDefinition" }
func (s *IndexDefinitionClass) GetExtend() *string      { return nil }
func (s *IndexDefinitionClass) GetImplements() []string { return nil }
func (s *IndexDefinitionClass) AsString() string        { return "IndexDefinition{}" }
func (s *IndexDefinitionClass) GetSource() any          { return s.source }
func (s *IndexDefinitionClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *IndexDefinitionClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *IndexDefinitionClass) GetConstruct() data.Method { return nil }

func (s *IndexDefinitionClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "KeyType":
		return node.NewProperty(nil, "KeyType", "public", true, data.NewAnyValue(s.source.KeyType)), true
	case "Prefixes":
		return node.NewProperty(nil, "Prefixes", "public", true, data.NewAnyValue(s.source.Prefixes)), true
	case "DefaultScore":
		return node.NewProperty(nil, "DefaultScore", "public", true, data.NewAnyValue(s.source.DefaultScore)), true
	}
	return nil, false
}

func (s *IndexDefinitionClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"KeyType":      node.NewProperty(nil, "KeyType", "public", true, data.NewAnyValue(nil)),
		"Prefixes":     node.NewProperty(nil, "Prefixes", "public", true, data.NewAnyValue(nil)),
		"DefaultScore": node.NewProperty(nil, "DefaultScore", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *IndexDefinitionClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "KeyType":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.KeyType = val
		return nil
	case "Prefixes":
		val, err := utils.Convert[[]string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Prefixes = val
		return nil
	case "DefaultScore":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.DefaultScore = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
