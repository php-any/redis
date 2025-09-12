package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewLibraryClass() data.ClassStmt {
	return &LibraryClass{
		source: nil,
	}
}

func NewLibraryClassFrom(source *v9src.Library) data.ClassStmt {
	return &LibraryClass{
		source: source,
	}
}

type LibraryClass struct {
	node.Node
	source *v9src.Library
}

func (s *LibraryClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewLibraryClassFrom(&v9src.Library{}), ctx.CreateBaseContext()), nil
}

func (s *LibraryClass) GetName() string         { return "redis\\Library" }
func (s *LibraryClass) GetExtend() *string      { return nil }
func (s *LibraryClass) GetImplements() []string { return nil }
func (s *LibraryClass) AsString() string        { return "Library{}" }
func (s *LibraryClass) GetSource() any          { return s.source }
func (s *LibraryClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *LibraryClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *LibraryClass) GetConstruct() data.Method { return nil }

func (s *LibraryClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Name":
		return node.NewProperty(nil, "Name", "public", true, data.NewAnyValue(s.source.Name)), true
	case "Engine":
		return node.NewProperty(nil, "Engine", "public", true, data.NewAnyValue(s.source.Engine)), true
	case "Functions":
		return node.NewProperty(nil, "Functions", "public", true, data.NewAnyValue(s.source.Functions)), true
	case "Code":
		return node.NewProperty(nil, "Code", "public", true, data.NewAnyValue(s.source.Code)), true
	}
	return nil, false
}

func (s *LibraryClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Name":      node.NewProperty(nil, "Name", "public", true, data.NewAnyValue(nil)),
		"Engine":    node.NewProperty(nil, "Engine", "public", true, data.NewAnyValue(nil)),
		"Functions": node.NewProperty(nil, "Functions", "public", true, data.NewAnyValue(nil)),
		"Code":      node.NewProperty(nil, "Code", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *LibraryClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Name":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Name = val
		return nil
	case "Engine":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Engine = val
		return nil
	case "Functions":
		val, err := utils.Convert[[]v9src.Function](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Functions = val
		return nil
	case "Code":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Code = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
