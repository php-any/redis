package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTFlatOptionsClass() data.ClassStmt {
	return &FTFlatOptionsClass{
		source: nil,
	}
}

func NewFTFlatOptionsClassFrom(source *v9src.FTFlatOptions) data.ClassStmt {
	return &FTFlatOptionsClass{
		source: source,
	}
}

type FTFlatOptionsClass struct {
	node.Node
	source *v9src.FTFlatOptions
}

func (s *FTFlatOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTFlatOptionsClassFrom(&v9src.FTFlatOptions{}), ctx.CreateBaseContext()), nil
}

func (s *FTFlatOptionsClass) GetName() string         { return "redis\\FTFlatOptions" }
func (s *FTFlatOptionsClass) GetExtend() *string      { return nil }
func (s *FTFlatOptionsClass) GetImplements() []string { return nil }
func (s *FTFlatOptionsClass) AsString() string        { return "FTFlatOptions{}" }
func (s *FTFlatOptionsClass) GetSource() any          { return s.source }
func (s *FTFlatOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTFlatOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTFlatOptionsClass) GetConstruct() data.Method { return nil }

func (s *FTFlatOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Type":
		return node.NewProperty(nil, "Type", "public", true, data.NewAnyValue(s.source.Type)), true
	case "Dim":
		return node.NewProperty(nil, "Dim", "public", true, data.NewAnyValue(s.source.Dim)), true
	case "DistanceMetric":
		return node.NewProperty(nil, "DistanceMetric", "public", true, data.NewAnyValue(s.source.DistanceMetric)), true
	case "InitialCapacity":
		return node.NewProperty(nil, "InitialCapacity", "public", true, data.NewAnyValue(s.source.InitialCapacity)), true
	case "BlockSize":
		return node.NewProperty(nil, "BlockSize", "public", true, data.NewAnyValue(s.source.BlockSize)), true
	}
	return nil, false
}

func (s *FTFlatOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Type":            node.NewProperty(nil, "Type", "public", true, data.NewAnyValue(nil)),
		"Dim":             node.NewProperty(nil, "Dim", "public", true, data.NewAnyValue(nil)),
		"DistanceMetric":  node.NewProperty(nil, "DistanceMetric", "public", true, data.NewAnyValue(nil)),
		"InitialCapacity": node.NewProperty(nil, "InitialCapacity", "public", true, data.NewAnyValue(nil)),
		"BlockSize":       node.NewProperty(nil, "BlockSize", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTFlatOptionsClass) SetProperty(name string, value data.Value) data.Control {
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
	case "BlockSize":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.BlockSize = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
