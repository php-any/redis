package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTHNSWOptionsClass() data.ClassStmt {
	return &FTHNSWOptionsClass{
		source: nil,
	}
}

func NewFTHNSWOptionsClassFrom(source *v9src.FTHNSWOptions) data.ClassStmt {
	return &FTHNSWOptionsClass{
		source: source,
	}
}

type FTHNSWOptionsClass struct {
	node.Node
	source *v9src.FTHNSWOptions
}

func (s *FTHNSWOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTHNSWOptionsClassFrom(&v9src.FTHNSWOptions{}), ctx.CreateBaseContext()), nil
}

func (s *FTHNSWOptionsClass) GetName() string         { return "redis\\FTHNSWOptions" }
func (s *FTHNSWOptionsClass) GetExtend() *string      { return nil }
func (s *FTHNSWOptionsClass) GetImplements() []string { return nil }
func (s *FTHNSWOptionsClass) AsString() string        { return "FTHNSWOptions{}" }
func (s *FTHNSWOptionsClass) GetSource() any          { return s.source }
func (s *FTHNSWOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTHNSWOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTHNSWOptionsClass) GetConstruct() data.Method { return nil }

func (s *FTHNSWOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Type":
		return node.NewProperty(nil, "Type", "public", true, data.NewAnyValue(s.source.Type)), true
	case "Dim":
		return node.NewProperty(nil, "Dim", "public", true, data.NewAnyValue(s.source.Dim)), true
	case "DistanceMetric":
		return node.NewProperty(nil, "DistanceMetric", "public", true, data.NewAnyValue(s.source.DistanceMetric)), true
	case "InitialCapacity":
		return node.NewProperty(nil, "InitialCapacity", "public", true, data.NewAnyValue(s.source.InitialCapacity)), true
	case "MaxEdgesPerNode":
		return node.NewProperty(nil, "MaxEdgesPerNode", "public", true, data.NewAnyValue(s.source.MaxEdgesPerNode)), true
	case "MaxAllowedEdgesPerNode":
		return node.NewProperty(nil, "MaxAllowedEdgesPerNode", "public", true, data.NewAnyValue(s.source.MaxAllowedEdgesPerNode)), true
	case "EFRunTime":
		return node.NewProperty(nil, "EFRunTime", "public", true, data.NewAnyValue(s.source.EFRunTime)), true
	case "Epsilon":
		return node.NewProperty(nil, "Epsilon", "public", true, data.NewAnyValue(s.source.Epsilon)), true
	}
	return nil, false
}

func (s *FTHNSWOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Type":                   node.NewProperty(nil, "Type", "public", true, data.NewAnyValue(nil)),
		"Dim":                    node.NewProperty(nil, "Dim", "public", true, data.NewAnyValue(nil)),
		"DistanceMetric":         node.NewProperty(nil, "DistanceMetric", "public", true, data.NewAnyValue(nil)),
		"InitialCapacity":        node.NewProperty(nil, "InitialCapacity", "public", true, data.NewAnyValue(nil)),
		"MaxEdgesPerNode":        node.NewProperty(nil, "MaxEdgesPerNode", "public", true, data.NewAnyValue(nil)),
		"MaxAllowedEdgesPerNode": node.NewProperty(nil, "MaxAllowedEdgesPerNode", "public", true, data.NewAnyValue(nil)),
		"EFRunTime":              node.NewProperty(nil, "EFRunTime", "public", true, data.NewAnyValue(nil)),
		"Epsilon":                node.NewProperty(nil, "Epsilon", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTHNSWOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Type":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Type = val
		return nil
	case "Dim":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Dim = val
		return nil
	case "DistanceMetric":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.DistanceMetric = val
		return nil
	case "InitialCapacity":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.InitialCapacity = val
		return nil
	case "MaxEdgesPerNode":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MaxEdgesPerNode = val
		return nil
	case "MaxAllowedEdgesPerNode":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MaxAllowedEdgesPerNode = val
		return nil
	case "EFRunTime":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.EFRunTime = val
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
