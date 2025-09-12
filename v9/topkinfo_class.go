package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTopKInfoClass() data.ClassStmt {
	return &TopKInfoClass{
		source: nil,
	}
}

func NewTopKInfoClassFrom(source *v9src.TopKInfo) data.ClassStmt {
	return &TopKInfoClass{
		source: source,
	}
}

type TopKInfoClass struct {
	node.Node
	source *v9src.TopKInfo
}

func (s *TopKInfoClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTopKInfoClassFrom(&v9src.TopKInfo{}), ctx.CreateBaseContext()), nil
}

func (s *TopKInfoClass) GetName() string         { return "redis\\TopKInfo" }
func (s *TopKInfoClass) GetExtend() *string      { return nil }
func (s *TopKInfoClass) GetImplements() []string { return nil }
func (s *TopKInfoClass) AsString() string        { return "TopKInfo{}" }
func (s *TopKInfoClass) GetSource() any          { return s.source }
func (s *TopKInfoClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *TopKInfoClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *TopKInfoClass) GetConstruct() data.Method { return nil }

func (s *TopKInfoClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "K":
		return node.NewProperty(nil, "K", "public", true, data.NewAnyValue(s.source.K)), true
	case "Width":
		return node.NewProperty(nil, "Width", "public", true, data.NewAnyValue(s.source.Width)), true
	case "Depth":
		return node.NewProperty(nil, "Depth", "public", true, data.NewAnyValue(s.source.Depth)), true
	case "Decay":
		return node.NewProperty(nil, "Decay", "public", true, data.NewAnyValue(s.source.Decay)), true
	}
	return nil, false
}

func (s *TopKInfoClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"K":     node.NewProperty(nil, "K", "public", true, data.NewAnyValue(nil)),
		"Width": node.NewProperty(nil, "Width", "public", true, data.NewAnyValue(nil)),
		"Depth": node.NewProperty(nil, "Depth", "public", true, data.NewAnyValue(nil)),
		"Decay": node.NewProperty(nil, "Decay", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *TopKInfoClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "K":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.K = val
		return nil
	case "Width":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Width = val
		return nil
	case "Depth":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Depth = val
		return nil
	case "Decay":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Decay = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
