package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewVSimArgsClass() data.ClassStmt {
	return &VSimArgsClass{
		source: nil,
	}
}

func NewVSimArgsClassFrom(source *v9src.VSimArgs) data.ClassStmt {
	return &VSimArgsClass{
		source: source,
	}
}

type VSimArgsClass struct {
	node.Node
	source *v9src.VSimArgs
}

func (s *VSimArgsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewVSimArgsClassFrom(&v9src.VSimArgs{}), ctx.CreateBaseContext()), nil
}

func (s *VSimArgsClass) GetName() string         { return "redis\\VSimArgs" }
func (s *VSimArgsClass) GetExtend() *string      { return nil }
func (s *VSimArgsClass) GetImplements() []string { return nil }
func (s *VSimArgsClass) AsString() string        { return "VSimArgs{}" }
func (s *VSimArgsClass) GetSource() any          { return s.source }
func (s *VSimArgsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *VSimArgsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *VSimArgsClass) GetConstruct() data.Method { return nil }

func (s *VSimArgsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Count":
		return node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(s.source.Count)), true
	case "EF":
		return node.NewProperty(nil, "EF", "public", true, data.NewAnyValue(s.source.EF)), true
	case "Filter":
		return node.NewProperty(nil, "Filter", "public", true, data.NewAnyValue(s.source.Filter)), true
	case "FilterEF":
		return node.NewProperty(nil, "FilterEF", "public", true, data.NewAnyValue(s.source.FilterEF)), true
	case "Truth":
		return node.NewProperty(nil, "Truth", "public", true, data.NewAnyValue(s.source.Truth)), true
	case "NoThread":
		return node.NewProperty(nil, "NoThread", "public", true, data.NewAnyValue(s.source.NoThread)), true
	case "Epsilon":
		return node.NewProperty(nil, "Epsilon", "public", true, data.NewAnyValue(s.source.Epsilon)), true
	}
	return nil, false
}

func (s *VSimArgsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Count":    node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(nil)),
		"EF":       node.NewProperty(nil, "EF", "public", true, data.NewAnyValue(nil)),
		"Filter":   node.NewProperty(nil, "Filter", "public", true, data.NewAnyValue(nil)),
		"FilterEF": node.NewProperty(nil, "FilterEF", "public", true, data.NewAnyValue(nil)),
		"Truth":    node.NewProperty(nil, "Truth", "public", true, data.NewAnyValue(nil)),
		"NoThread": node.NewProperty(nil, "NoThread", "public", true, data.NewAnyValue(nil)),
		"Epsilon":  node.NewProperty(nil, "Epsilon", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *VSimArgsClass) SetProperty(name string, value data.Value) data.Control {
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
	case "EF":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.EF = val
		return nil
	case "Filter":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Filter = val
		return nil
	case "FilterEF":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.FilterEF = val
		return nil
	case "Truth":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Truth = val
		return nil
	case "NoThread":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NoThread = val
		return nil
	case "Epsilon":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Epsilon = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
