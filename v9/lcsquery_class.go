package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewLCSQueryClass() data.ClassStmt {
	return &LCSQueryClass{
		source: nil,
	}
}

func NewLCSQueryClassFrom(source *v9src.LCSQuery) data.ClassStmt {
	return &LCSQueryClass{
		source: source,
	}
}

type LCSQueryClass struct {
	node.Node
	source *v9src.LCSQuery
}

func (s *LCSQueryClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewLCSQueryClassFrom(&v9src.LCSQuery{}), ctx.CreateBaseContext()), nil
}

func (s *LCSQueryClass) GetName() string         { return "redis\\LCSQuery" }
func (s *LCSQueryClass) GetExtend() *string      { return nil }
func (s *LCSQueryClass) GetImplements() []string { return nil }
func (s *LCSQueryClass) AsString() string        { return "LCSQuery{}" }
func (s *LCSQueryClass) GetSource() any          { return s.source }
func (s *LCSQueryClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *LCSQueryClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *LCSQueryClass) GetConstruct() data.Method { return nil }

func (s *LCSQueryClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Key1":
		return node.NewProperty(nil, "Key1", "public", true, data.NewAnyValue(s.source.Key1)), true
	case "Key2":
		return node.NewProperty(nil, "Key2", "public", true, data.NewAnyValue(s.source.Key2)), true
	case "Len":
		return node.NewProperty(nil, "Len", "public", true, data.NewAnyValue(s.source.Len)), true
	case "Idx":
		return node.NewProperty(nil, "Idx", "public", true, data.NewAnyValue(s.source.Idx)), true
	case "MinMatchLen":
		return node.NewProperty(nil, "MinMatchLen", "public", true, data.NewAnyValue(s.source.MinMatchLen)), true
	case "WithMatchLen":
		return node.NewProperty(nil, "WithMatchLen", "public", true, data.NewAnyValue(s.source.WithMatchLen)), true
	}
	return nil, false
}

func (s *LCSQueryClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Key1":         node.NewProperty(nil, "Key1", "public", true, data.NewAnyValue(nil)),
		"Key2":         node.NewProperty(nil, "Key2", "public", true, data.NewAnyValue(nil)),
		"Len":          node.NewProperty(nil, "Len", "public", true, data.NewAnyValue(nil)),
		"Idx":          node.NewProperty(nil, "Idx", "public", true, data.NewAnyValue(nil)),
		"MinMatchLen":  node.NewProperty(nil, "MinMatchLen", "public", true, data.NewAnyValue(nil)),
		"WithMatchLen": node.NewProperty(nil, "WithMatchLen", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *LCSQueryClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Key1":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Key1 = val
		return nil
	case "Key2":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Key2 = val
		return nil
	case "Len":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Len = val
		return nil
	case "Idx":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Idx = val
		return nil
	case "MinMatchLen":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MinMatchLen = val
		return nil
	case "WithMatchLen":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WithMatchLen = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
