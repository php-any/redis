package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXPendingClass() data.ClassStmt {
	return &XPendingClass{
		source: nil,
	}
}

func NewXPendingClassFrom(source *v9src.XPending) data.ClassStmt {
	return &XPendingClass{
		source: source,
	}
}

type XPendingClass struct {
	node.Node
	source *v9src.XPending
}

func (s *XPendingClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXPendingClassFrom(&v9src.XPending{}), ctx.CreateBaseContext()), nil
}

func (s *XPendingClass) GetName() string         { return "redis\\XPending" }
func (s *XPendingClass) GetExtend() *string      { return nil }
func (s *XPendingClass) GetImplements() []string { return nil }
func (s *XPendingClass) AsString() string        { return "XPending{}" }
func (s *XPendingClass) GetSource() any          { return s.source }
func (s *XPendingClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *XPendingClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *XPendingClass) GetConstruct() data.Method { return nil }

func (s *XPendingClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Count":
		return node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(s.source.Count)), true
	case "Lower":
		return node.NewProperty(nil, "Lower", "public", true, data.NewAnyValue(s.source.Lower)), true
	case "Higher":
		return node.NewProperty(nil, "Higher", "public", true, data.NewAnyValue(s.source.Higher)), true
	case "Consumers":
		return node.NewProperty(nil, "Consumers", "public", true, data.NewAnyValue(s.source.Consumers)), true
	}
	return nil, false
}

func (s *XPendingClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Count":     node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(nil)),
		"Lower":     node.NewProperty(nil, "Lower", "public", true, data.NewAnyValue(nil)),
		"Higher":    node.NewProperty(nil, "Higher", "public", true, data.NewAnyValue(nil)),
		"Consumers": node.NewProperty(nil, "Consumers", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *XPendingClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Count":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Count = val
		return nil
	case "Lower":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Lower = val
		return nil
	case "Higher":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Higher = val
		return nil
	case "Consumers":
		val, err := utils.Convert[map[string]int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Consumers = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
