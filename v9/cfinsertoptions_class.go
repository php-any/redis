package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewCFInsertOptionsClass() data.ClassStmt {
	return &CFInsertOptionsClass{
		source: nil,
	}
}

func NewCFInsertOptionsClassFrom(source *v9src.CFInsertOptions) data.ClassStmt {
	return &CFInsertOptionsClass{
		source: source,
	}
}

type CFInsertOptionsClass struct {
	node.Node
	source *v9src.CFInsertOptions
}

func (s *CFInsertOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewCFInsertOptionsClassFrom(&v9src.CFInsertOptions{}), ctx.CreateBaseContext()), nil
}

func (s *CFInsertOptionsClass) GetName() string         { return "redis\\CFInsertOptions" }
func (s *CFInsertOptionsClass) GetExtend() *string      { return nil }
func (s *CFInsertOptionsClass) GetImplements() []string { return nil }
func (s *CFInsertOptionsClass) AsString() string        { return "CFInsertOptions{}" }
func (s *CFInsertOptionsClass) GetSource() any          { return s.source }
func (s *CFInsertOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *CFInsertOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *CFInsertOptionsClass) GetConstruct() data.Method { return nil }

func (s *CFInsertOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Capacity":
		return node.NewProperty(nil, "Capacity", "public", true, data.NewAnyValue(s.source.Capacity)), true
	case "NoCreate":
		return node.NewProperty(nil, "NoCreate", "public", true, data.NewAnyValue(s.source.NoCreate)), true
	}
	return nil, false
}

func (s *CFInsertOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Capacity": node.NewProperty(nil, "Capacity", "public", true, data.NewAnyValue(nil)),
		"NoCreate": node.NewProperty(nil, "NoCreate", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *CFInsertOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Capacity":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Capacity = val
		return nil
	case "NoCreate":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NoCreate = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
