package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewZRangeByClass() data.ClassStmt {
	return &ZRangeByClass{
		source: nil,
	}
}

func NewZRangeByClassFrom(source *v9src.ZRangeBy) data.ClassStmt {
	return &ZRangeByClass{
		source: source,
	}
}

type ZRangeByClass struct {
	node.Node
	source *v9src.ZRangeBy
}

func (s *ZRangeByClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewZRangeByClassFrom(&v9src.ZRangeBy{}), ctx.CreateBaseContext()), nil
}

func (s *ZRangeByClass) GetName() string         { return "redis\\ZRangeBy" }
func (s *ZRangeByClass) GetExtend() *string      { return nil }
func (s *ZRangeByClass) GetImplements() []string { return nil }
func (s *ZRangeByClass) AsString() string        { return "ZRangeBy{}" }
func (s *ZRangeByClass) GetSource() any          { return s.source }
func (s *ZRangeByClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *ZRangeByClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *ZRangeByClass) GetConstruct() data.Method { return nil }

func (s *ZRangeByClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Min":
		return node.NewProperty(nil, "Min", "public", true, data.NewAnyValue(s.source.Min)), true
	case "Max":
		return node.NewProperty(nil, "Max", "public", true, data.NewAnyValue(s.source.Max)), true
	case "Offset":
		return node.NewProperty(nil, "Offset", "public", true, data.NewAnyValue(s.source.Offset)), true
	case "Count":
		return node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(s.source.Count)), true
	}
	return nil, false
}

func (s *ZRangeByClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Min":    node.NewProperty(nil, "Min", "public", true, data.NewAnyValue(nil)),
		"Max":    node.NewProperty(nil, "Max", "public", true, data.NewAnyValue(nil)),
		"Offset": node.NewProperty(nil, "Offset", "public", true, data.NewAnyValue(nil)),
		"Count":  node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *ZRangeByClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Min":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Min = val
		return nil
	case "Max":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Max = val
		return nil
	case "Offset":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Offset = val
		return nil
	case "Count":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Count = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
