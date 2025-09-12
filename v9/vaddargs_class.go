package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewVAddArgsClass() data.ClassStmt {
	return &VAddArgsClass{
		source: nil,
	}
}

func NewVAddArgsClassFrom(source *v9src.VAddArgs) data.ClassStmt {
	return &VAddArgsClass{
		source: source,
	}
}

type VAddArgsClass struct {
	node.Node
	source *v9src.VAddArgs
}

func (s *VAddArgsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewVAddArgsClassFrom(&v9src.VAddArgs{}), ctx.CreateBaseContext()), nil
}

func (s *VAddArgsClass) GetName() string         { return "redis\\VAddArgs" }
func (s *VAddArgsClass) GetExtend() *string      { return nil }
func (s *VAddArgsClass) GetImplements() []string { return nil }
func (s *VAddArgsClass) AsString() string        { return "VAddArgs{}" }
func (s *VAddArgsClass) GetSource() any          { return s.source }
func (s *VAddArgsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *VAddArgsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *VAddArgsClass) GetConstruct() data.Method { return nil }

func (s *VAddArgsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Reduce":
		return node.NewProperty(nil, "Reduce", "public", true, data.NewAnyValue(s.source.Reduce)), true
	case "Cas":
		return node.NewProperty(nil, "Cas", "public", true, data.NewAnyValue(s.source.Cas)), true
	case "NoQuant":
		return node.NewProperty(nil, "NoQuant", "public", true, data.NewAnyValue(s.source.NoQuant)), true
	case "Q8":
		return node.NewProperty(nil, "Q8", "public", true, data.NewAnyValue(s.source.Q8)), true
	case "Bin":
		return node.NewProperty(nil, "Bin", "public", true, data.NewAnyValue(s.source.Bin)), true
	case "EF":
		return node.NewProperty(nil, "EF", "public", true, data.NewAnyValue(s.source.EF)), true
	case "SetAttr":
		return node.NewProperty(nil, "SetAttr", "public", true, data.NewAnyValue(s.source.SetAttr)), true
	case "M":
		return node.NewProperty(nil, "M", "public", true, data.NewAnyValue(s.source.M)), true
	}
	return nil, false
}

func (s *VAddArgsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Reduce":  node.NewProperty(nil, "Reduce", "public", true, data.NewAnyValue(nil)),
		"Cas":     node.NewProperty(nil, "Cas", "public", true, data.NewAnyValue(nil)),
		"NoQuant": node.NewProperty(nil, "NoQuant", "public", true, data.NewAnyValue(nil)),
		"Q8":      node.NewProperty(nil, "Q8", "public", true, data.NewAnyValue(nil)),
		"Bin":     node.NewProperty(nil, "Bin", "public", true, data.NewAnyValue(nil)),
		"EF":      node.NewProperty(nil, "EF", "public", true, data.NewAnyValue(nil)),
		"SetAttr": node.NewProperty(nil, "SetAttr", "public", true, data.NewAnyValue(nil)),
		"M":       node.NewProperty(nil, "M", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *VAddArgsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Reduce":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Reduce = val
		return nil
	case "Cas":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Cas = val
		return nil
	case "NoQuant":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NoQuant = val
		return nil
	case "Q8":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Q8 = val
		return nil
	case "Bin":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Bin = val
		return nil
	case "EF":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.EF = val
		return nil
	case "SetAttr":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.SetAttr = val
		return nil
	case "M":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.M = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
