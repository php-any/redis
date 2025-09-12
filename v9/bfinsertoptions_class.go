package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewBFInsertOptionsClass() data.ClassStmt {
	return &BFInsertOptionsClass{
		source: nil,
	}
}

func NewBFInsertOptionsClassFrom(source *v9src.BFInsertOptions) data.ClassStmt {
	return &BFInsertOptionsClass{
		source: source,
	}
}

type BFInsertOptionsClass struct {
	node.Node
	source *v9src.BFInsertOptions
}

func (s *BFInsertOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewBFInsertOptionsClassFrom(&v9src.BFInsertOptions{}), ctx.CreateBaseContext()), nil
}

func (s *BFInsertOptionsClass) GetName() string         { return "redis\\BFInsertOptions" }
func (s *BFInsertOptionsClass) GetExtend() *string      { return nil }
func (s *BFInsertOptionsClass) GetImplements() []string { return nil }
func (s *BFInsertOptionsClass) AsString() string        { return "BFInsertOptions{}" }
func (s *BFInsertOptionsClass) GetSource() any          { return s.source }
func (s *BFInsertOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *BFInsertOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *BFInsertOptionsClass) GetConstruct() data.Method { return nil }

func (s *BFInsertOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Capacity":
		return node.NewProperty(nil, "Capacity", "public", true, data.NewAnyValue(s.source.Capacity)), true
	case "Error":
		return node.NewProperty(nil, "Error", "public", true, data.NewAnyValue(s.source.Error)), true
	case "Expansion":
		return node.NewProperty(nil, "Expansion", "public", true, data.NewAnyValue(s.source.Expansion)), true
	case "NonScaling":
		return node.NewProperty(nil, "NonScaling", "public", true, data.NewAnyValue(s.source.NonScaling)), true
	case "NoCreate":
		return node.NewProperty(nil, "NoCreate", "public", true, data.NewAnyValue(s.source.NoCreate)), true
	}
	return nil, false
}

func (s *BFInsertOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Capacity":   node.NewProperty(nil, "Capacity", "public", true, data.NewAnyValue(nil)),
		"Error":      node.NewProperty(nil, "Error", "public", true, data.NewAnyValue(nil)),
		"Expansion":  node.NewProperty(nil, "Expansion", "public", true, data.NewAnyValue(nil)),
		"NonScaling": node.NewProperty(nil, "NonScaling", "public", true, data.NewAnyValue(nil)),
		"NoCreate":   node.NewProperty(nil, "NoCreate", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *BFInsertOptionsClass) SetProperty(name string, value data.Value) data.Control {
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
