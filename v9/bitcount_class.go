package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewBitCountClass() data.ClassStmt {
	return &BitCountClass{
		source: nil,
	}
}

func NewBitCountClassFrom(source *v9src.BitCount) data.ClassStmt {
	return &BitCountClass{
		source: source,
	}
}

type BitCountClass struct {
	node.Node
	source *v9src.BitCount
}

func (s *BitCountClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewBitCountClassFrom(&v9src.BitCount{}), ctx.CreateBaseContext()), nil
}

func (s *BitCountClass) GetName() string         { return "redis\\BitCount" }
func (s *BitCountClass) GetExtend() *string      { return nil }
func (s *BitCountClass) GetImplements() []string { return nil }
func (s *BitCountClass) AsString() string        { return "BitCount{}" }
func (s *BitCountClass) GetSource() any          { return s.source }
func (s *BitCountClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *BitCountClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *BitCountClass) GetConstruct() data.Method { return nil }

func (s *BitCountClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Start":
		return node.NewProperty(nil, "Start", "public", true, data.NewAnyValue(s.source.Start)), true
	case "End":
		return node.NewProperty(nil, "End", "public", true, data.NewAnyValue(s.source.End)), true
	case "Unit":
		return node.NewProperty(nil, "Unit", "public", true, data.NewAnyValue(s.source.Unit)), true
	}
	return nil, false
}

func (s *BitCountClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Start": node.NewProperty(nil, "Start", "public", true, data.NewAnyValue(nil)),
		"End":   node.NewProperty(nil, "End", "public", true, data.NewAnyValue(nil)),
		"Unit":  node.NewProperty(nil, "Unit", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *BitCountClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Start":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Start = val
		return nil
	case "End":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.End = val
		return nil
	case "Unit":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Unit = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
