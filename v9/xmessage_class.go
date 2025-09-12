package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXMessageClass() data.ClassStmt {
	return &XMessageClass{
		source: nil,
	}
}

func NewXMessageClassFrom(source *v9src.XMessage) data.ClassStmt {
	return &XMessageClass{
		source: source,
	}
}

type XMessageClass struct {
	node.Node
	source *v9src.XMessage
}

func (s *XMessageClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXMessageClassFrom(&v9src.XMessage{}), ctx.CreateBaseContext()), nil
}

func (s *XMessageClass) GetName() string         { return "redis\\XMessage" }
func (s *XMessageClass) GetExtend() *string      { return nil }
func (s *XMessageClass) GetImplements() []string { return nil }
func (s *XMessageClass) AsString() string        { return "XMessage{}" }
func (s *XMessageClass) GetSource() any          { return s.source }
func (s *XMessageClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *XMessageClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *XMessageClass) GetConstruct() data.Method { return nil }

func (s *XMessageClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "ID":
		return node.NewProperty(nil, "ID", "public", true, data.NewAnyValue(s.source.ID)), true
	case "Values":
		return node.NewProperty(nil, "Values", "public", true, data.NewAnyValue(s.source.Values)), true
	}
	return nil, false
}

func (s *XMessageClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"ID":     node.NewProperty(nil, "ID", "public", true, data.NewAnyValue(nil)),
		"Values": node.NewProperty(nil, "Values", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *XMessageClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "ID":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ID = val
		return nil
	case "Values":
		val, err := utils.Convert[map[string]interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Values = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
