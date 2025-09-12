package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFilterByClass() data.ClassStmt {
	return &FilterByClass{
		source: nil,
	}
}

func NewFilterByClassFrom(source *v9src.FilterBy) data.ClassStmt {
	return &FilterByClass{
		source: source,
	}
}

type FilterByClass struct {
	node.Node
	source *v9src.FilterBy
}

func (s *FilterByClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFilterByClassFrom(&v9src.FilterBy{}), ctx.CreateBaseContext()), nil
}

func (s *FilterByClass) GetName() string         { return "redis\\FilterBy" }
func (s *FilterByClass) GetExtend() *string      { return nil }
func (s *FilterByClass) GetImplements() []string { return nil }
func (s *FilterByClass) AsString() string        { return "FilterBy{}" }
func (s *FilterByClass) GetSource() any          { return s.source }
func (s *FilterByClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FilterByClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FilterByClass) GetConstruct() data.Method { return nil }

func (s *FilterByClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Module":
		return node.NewProperty(nil, "Module", "public", true, data.NewAnyValue(s.source.Module)), true
	case "ACLCat":
		return node.NewProperty(nil, "ACLCat", "public", true, data.NewAnyValue(s.source.ACLCat)), true
	case "Pattern":
		return node.NewProperty(nil, "Pattern", "public", true, data.NewAnyValue(s.source.Pattern)), true
	}
	return nil, false
}

func (s *FilterByClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Module":  node.NewProperty(nil, "Module", "public", true, data.NewAnyValue(nil)),
		"ACLCat":  node.NewProperty(nil, "ACLCat", "public", true, data.NewAnyValue(nil)),
		"Pattern": node.NewProperty(nil, "Pattern", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FilterByClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Module":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Module = val
		return nil
	case "ACLCat":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ACLCat = val
		return nil
	case "Pattern":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Pattern = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
