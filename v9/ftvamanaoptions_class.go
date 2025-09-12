package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTVamanaOptionsClass() data.ClassStmt {
	return &FTVamanaOptionsClass{
		source: nil,
	}
}

func NewFTVamanaOptionsClassFrom(source *v9src.FTVamanaOptions) data.ClassStmt {
	return &FTVamanaOptionsClass{
		source: source,
	}
}

type FTVamanaOptionsClass struct {
	node.Node
	source *v9src.FTVamanaOptions
}

func (s *FTVamanaOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTVamanaOptionsClassFrom(&v9src.FTVamanaOptions{}), ctx.CreateBaseContext()), nil
}

func (s *FTVamanaOptionsClass) GetName() string         { return "redis\\FTVamanaOptions" }
func (s *FTVamanaOptionsClass) GetExtend() *string      { return nil }
func (s *FTVamanaOptionsClass) GetImplements() []string { return nil }
func (s *FTVamanaOptionsClass) AsString() string        { return "FTVamanaOptions{}" }
func (s *FTVamanaOptionsClass) GetSource() any          { return s.source }
func (s *FTVamanaOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTVamanaOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTVamanaOptionsClass) GetConstruct() data.Method { return nil }

func (s *FTVamanaOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Type":
		return node.NewProperty(nil, "Type", "public", true, data.NewAnyValue(s.source.Type)), true
	case "Dim":
		return node.NewProperty(nil, "Dim", "public", true, data.NewAnyValue(s.source.Dim)), true
	case "DistanceMetric":
		return node.NewProperty(nil, "DistanceMetric", "public", true, data.NewAnyValue(s.source.DistanceMetric)), true
	case "Compression":
		return node.NewProperty(nil, "Compression", "public", true, data.NewAnyValue(s.source.Compression)), true
	case "ConstructionWindowSize":
		return node.NewProperty(nil, "ConstructionWindowSize", "public", true, data.NewAnyValue(s.source.ConstructionWindowSize)), true
	case "GraphMaxDegree":
		return node.NewProperty(nil, "GraphMaxDegree", "public", true, data.NewAnyValue(s.source.GraphMaxDegree)), true
	case "SearchWindowSize":
		return node.NewProperty(nil, "SearchWindowSize", "public", true, data.NewAnyValue(s.source.SearchWindowSize)), true
	case "Epsilon":
		return node.NewProperty(nil, "Epsilon", "public", true, data.NewAnyValue(s.source.Epsilon)), true
	case "TrainingThreshold":
		return node.NewProperty(nil, "TrainingThreshold", "public", true, data.NewAnyValue(s.source.TrainingThreshold)), true
	case "ReduceDim":
		return node.NewProperty(nil, "ReduceDim", "public", true, data.NewAnyValue(s.source.ReduceDim)), true
	}
	return nil, false
}

func (s *FTVamanaOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Type":                   node.NewProperty(nil, "Type", "public", true, data.NewAnyValue(nil)),
		"Dim":                    node.NewProperty(nil, "Dim", "public", true, data.NewAnyValue(nil)),
		"DistanceMetric":         node.NewProperty(nil, "DistanceMetric", "public", true, data.NewAnyValue(nil)),
		"Compression":            node.NewProperty(nil, "Compression", "public", true, data.NewAnyValue(nil)),
		"ConstructionWindowSize": node.NewProperty(nil, "ConstructionWindowSize", "public", true, data.NewAnyValue(nil)),
		"GraphMaxDegree":         node.NewProperty(nil, "GraphMaxDegree", "public", true, data.NewAnyValue(nil)),
		"SearchWindowSize":       node.NewProperty(nil, "SearchWindowSize", "public", true, data.NewAnyValue(nil)),
		"Epsilon":                node.NewProperty(nil, "Epsilon", "public", true, data.NewAnyValue(nil)),
		"TrainingThreshold":      node.NewProperty(nil, "TrainingThreshold", "public", true, data.NewAnyValue(nil)),
		"ReduceDim":              node.NewProperty(nil, "ReduceDim", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTVamanaOptionsClass) SetProperty(name string, value data.Value) data.Control {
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
	case "Compression":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Compression = val
		return nil
	case "ConstructionWindowSize":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ConstructionWindowSize = val
		return nil
	case "GraphMaxDegree":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.GraphMaxDegree = val
		return nil
	case "SearchWindowSize":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.SearchWindowSize = val
		return nil
	case "Epsilon":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Epsilon = val
		return nil
	case "TrainingThreshold":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.TrainingThreshold = val
		return nil
	case "ReduceDim":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ReduceDim = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
