package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewJSONGetArgsClass() data.ClassStmt {
	return &JSONGetArgsClass{
		source: nil,
	}
}

func NewJSONGetArgsClassFrom(source *v9src.JSONGetArgs) data.ClassStmt {
	return &JSONGetArgsClass{
		source: source,
	}
}

type JSONGetArgsClass struct {
	node.Node
	source *v9src.JSONGetArgs
}

func (s *JSONGetArgsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewJSONGetArgsClassFrom(&v9src.JSONGetArgs{}), ctx.CreateBaseContext()), nil
}

func (s *JSONGetArgsClass) GetName() string         { return "redis\\JSONGetArgs" }
func (s *JSONGetArgsClass) GetExtend() *string      { return nil }
func (s *JSONGetArgsClass) GetImplements() []string { return nil }
func (s *JSONGetArgsClass) AsString() string        { return "JSONGetArgs{}" }
func (s *JSONGetArgsClass) GetSource() any          { return s.source }
func (s *JSONGetArgsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *JSONGetArgsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *JSONGetArgsClass) GetConstruct() data.Method { return nil }

func (s *JSONGetArgsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Indent":
		return node.NewProperty(nil, "Indent", "public", true, data.NewAnyValue(s.source.Indent)), true
	case "Newline":
		return node.NewProperty(nil, "Newline", "public", true, data.NewAnyValue(s.source.Newline)), true
	case "Space":
		return node.NewProperty(nil, "Space", "public", true, data.NewAnyValue(s.source.Space)), true
	}
	return nil, false
}

func (s *JSONGetArgsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Indent":  node.NewProperty(nil, "Indent", "public", true, data.NewAnyValue(nil)),
		"Newline": node.NewProperty(nil, "Newline", "public", true, data.NewAnyValue(nil)),
		"Space":   node.NewProperty(nil, "Space", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *JSONGetArgsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Indent":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Indent = val
		return nil
	case "Newline":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Newline = val
		return nil
	case "Space":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Space = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
