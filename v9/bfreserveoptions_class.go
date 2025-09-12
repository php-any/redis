package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewBFReserveOptionsClass() data.ClassStmt {
	return &BFReserveOptionsClass{
		source: nil,
	}
}

func NewBFReserveOptionsClassFrom(source *v9src.BFReserveOptions) data.ClassStmt {
	return &BFReserveOptionsClass{
		source: source,
	}
}

type BFReserveOptionsClass struct {
	node.Node
	source *v9src.BFReserveOptions
}

func (s *BFReserveOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewBFReserveOptionsClassFrom(&v9src.BFReserveOptions{}), ctx.CreateBaseContext()), nil
}

func (s *BFReserveOptionsClass) GetName() string         { return "redis\\BFReserveOptions" }
func (s *BFReserveOptionsClass) GetExtend() *string      { return nil }
func (s *BFReserveOptionsClass) GetImplements() []string { return nil }
func (s *BFReserveOptionsClass) AsString() string        { return "BFReserveOptions{}" }
func (s *BFReserveOptionsClass) GetSource() any          { return s.source }
func (s *BFReserveOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *BFReserveOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *BFReserveOptionsClass) GetConstruct() data.Method { return nil }

func (s *BFReserveOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Capacity":
		return node.NewProperty(nil, "Capacity", "public", true, data.NewAnyValue(s.source.Capacity)), true
	case "Error":
		return node.NewProperty(nil, "Error", "public", true, data.NewAnyValue(s.source.Error)), true
	case "Expansion":
		return node.NewProperty(nil, "Expansion", "public", true, data.NewAnyValue(s.source.Expansion)), true
	case "NonScaling":
		return node.NewProperty(nil, "NonScaling", "public", true, data.NewAnyValue(s.source.NonScaling)), true
	}
	return nil, false
}

func (s *BFReserveOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Capacity":   node.NewProperty(nil, "Capacity", "public", true, data.NewAnyValue(nil)),
		"Error":      node.NewProperty(nil, "Error", "public", true, data.NewAnyValue(nil)),
		"Expansion":  node.NewProperty(nil, "Expansion", "public", true, data.NewAnyValue(nil)),
		"NonScaling": node.NewProperty(nil, "NonScaling", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *BFReserveOptionsClass) SetProperty(name string, value data.Value) data.Control {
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
	case "Error":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Error = val
		return nil
	case "Expansion":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Expansion = val
		return nil
	case "NonScaling":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NonScaling = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
