package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewACLCatArgsClass() data.ClassStmt {
	return &ACLCatArgsClass{
		source: nil,
	}
}

func NewACLCatArgsClassFrom(source *v9src.ACLCatArgs) data.ClassStmt {
	return &ACLCatArgsClass{
		source: source,
	}
}

type ACLCatArgsClass struct {
	node.Node
	source *v9src.ACLCatArgs
}

func (s *ACLCatArgsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewACLCatArgsClassFrom(&v9src.ACLCatArgs{}), ctx.CreateBaseContext()), nil
}

func (s *ACLCatArgsClass) GetName() string         { return "redis\\ACLCatArgs" }
func (s *ACLCatArgsClass) GetExtend() *string      { return nil }
func (s *ACLCatArgsClass) GetImplements() []string { return nil }
func (s *ACLCatArgsClass) AsString() string        { return "ACLCatArgs{}" }
func (s *ACLCatArgsClass) GetSource() any          { return s.source }
func (s *ACLCatArgsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *ACLCatArgsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *ACLCatArgsClass) GetConstruct() data.Method { return nil }

func (s *ACLCatArgsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Category":
		return node.NewProperty(nil, "Category", "public", true, data.NewAnyValue(s.source.Category)), true
	}
	return nil, false
}

func (s *ACLCatArgsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Category": node.NewProperty(nil, "Category", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *ACLCatArgsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Category":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Category = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
