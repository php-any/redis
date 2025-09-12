package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewGeoRadiusQueryClass() data.ClassStmt {
	return &GeoRadiusQueryClass{
		source: nil,
	}
}

func NewGeoRadiusQueryClassFrom(source *v9src.GeoRadiusQuery) data.ClassStmt {
	return &GeoRadiusQueryClass{
		source: source,
	}
}

type GeoRadiusQueryClass struct {
	node.Node
	source *v9src.GeoRadiusQuery
}

func (s *GeoRadiusQueryClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewGeoRadiusQueryClassFrom(&v9src.GeoRadiusQuery{}), ctx.CreateBaseContext()), nil
}

func (s *GeoRadiusQueryClass) GetName() string         { return "redis\\GeoRadiusQuery" }
func (s *GeoRadiusQueryClass) GetExtend() *string      { return nil }
func (s *GeoRadiusQueryClass) GetImplements() []string { return nil }
func (s *GeoRadiusQueryClass) AsString() string        { return "GeoRadiusQuery{}" }
func (s *GeoRadiusQueryClass) GetSource() any          { return s.source }
func (s *GeoRadiusQueryClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *GeoRadiusQueryClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *GeoRadiusQueryClass) GetConstruct() data.Method { return nil }

func (s *GeoRadiusQueryClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Radius":
		return node.NewProperty(nil, "Radius", "public", true, data.NewAnyValue(s.source.Radius)), true
	case "Unit":
		return node.NewProperty(nil, "Unit", "public", true, data.NewAnyValue(s.source.Unit)), true
	case "WithCoord":
		return node.NewProperty(nil, "WithCoord", "public", true, data.NewAnyValue(s.source.WithCoord)), true
	case "WithDist":
		return node.NewProperty(nil, "WithDist", "public", true, data.NewAnyValue(s.source.WithDist)), true
	case "WithGeoHash":
		return node.NewProperty(nil, "WithGeoHash", "public", true, data.NewAnyValue(s.source.WithGeoHash)), true
	case "Count":
		return node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(s.source.Count)), true
	case "Sort":
		return node.NewProperty(nil, "Sort", "public", true, data.NewAnyValue(s.source.Sort)), true
	case "Store":
		return node.NewProperty(nil, "Store", "public", true, data.NewAnyValue(s.source.Store)), true
	case "StoreDist":
		return node.NewProperty(nil, "StoreDist", "public", true, data.NewAnyValue(s.source.StoreDist)), true
	}
	return nil, false
}

func (s *GeoRadiusQueryClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Radius":      node.NewProperty(nil, "Radius", "public", true, data.NewAnyValue(nil)),
		"Unit":        node.NewProperty(nil, "Unit", "public", true, data.NewAnyValue(nil)),
		"WithCoord":   node.NewProperty(nil, "WithCoord", "public", true, data.NewAnyValue(nil)),
		"WithDist":    node.NewProperty(nil, "WithDist", "public", true, data.NewAnyValue(nil)),
		"WithGeoHash": node.NewProperty(nil, "WithGeoHash", "public", true, data.NewAnyValue(nil)),
		"Count":       node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(nil)),
		"Sort":        node.NewProperty(nil, "Sort", "public", true, data.NewAnyValue(nil)),
		"Store":       node.NewProperty(nil, "Store", "public", true, data.NewAnyValue(nil)),
		"StoreDist":   node.NewProperty(nil, "StoreDist", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *GeoRadiusQueryClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Radius":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Radius = val
		return nil
	case "Unit":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Unit = val
		return nil
	case "WithCoord":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WithCoord = val
		return nil
	case "WithDist":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WithDist = val
		return nil
	case "WithGeoHash":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WithGeoHash = val
		return nil
	case "Count":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Count = val
		return nil
	case "Sort":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Sort = val
		return nil
	case "Store":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Store = val
		return nil
	case "StoreDist":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.StoreDist = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
