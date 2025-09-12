package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewGeoSearchQueryClass() data.ClassStmt {
	return &GeoSearchQueryClass{
		source: nil,
	}
}

func NewGeoSearchQueryClassFrom(source *v9src.GeoSearchQuery) data.ClassStmt {
	return &GeoSearchQueryClass{
		source: source,
	}
}

type GeoSearchQueryClass struct {
	node.Node
	source *v9src.GeoSearchQuery
}

func (s *GeoSearchQueryClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewGeoSearchQueryClassFrom(&v9src.GeoSearchQuery{}), ctx.CreateBaseContext()), nil
}

func (s *GeoSearchQueryClass) GetName() string         { return "redis\\GeoSearchQuery" }
func (s *GeoSearchQueryClass) GetExtend() *string      { return nil }
func (s *GeoSearchQueryClass) GetImplements() []string { return nil }
func (s *GeoSearchQueryClass) AsString() string        { return "GeoSearchQuery{}" }
func (s *GeoSearchQueryClass) GetSource() any          { return s.source }
func (s *GeoSearchQueryClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *GeoSearchQueryClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *GeoSearchQueryClass) GetConstruct() data.Method { return nil }

func (s *GeoSearchQueryClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Member":
		return node.NewProperty(nil, "Member", "public", true, data.NewAnyValue(s.source.Member)), true
	case "Longitude":
		return node.NewProperty(nil, "Longitude", "public", true, data.NewAnyValue(s.source.Longitude)), true
	case "Latitude":
		return node.NewProperty(nil, "Latitude", "public", true, data.NewAnyValue(s.source.Latitude)), true
	case "Radius":
		return node.NewProperty(nil, "Radius", "public", true, data.NewAnyValue(s.source.Radius)), true
	case "RadiusUnit":
		return node.NewProperty(nil, "RadiusUnit", "public", true, data.NewAnyValue(s.source.RadiusUnit)), true
	case "BoxWidth":
		return node.NewProperty(nil, "BoxWidth", "public", true, data.NewAnyValue(s.source.BoxWidth)), true
	case "BoxHeight":
		return node.NewProperty(nil, "BoxHeight", "public", true, data.NewAnyValue(s.source.BoxHeight)), true
	case "BoxUnit":
		return node.NewProperty(nil, "BoxUnit", "public", true, data.NewAnyValue(s.source.BoxUnit)), true
	case "Sort":
		return node.NewProperty(nil, "Sort", "public", true, data.NewAnyValue(s.source.Sort)), true
	case "Count":
		return node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(s.source.Count)), true
	case "CountAny":
		return node.NewProperty(nil, "CountAny", "public", true, data.NewAnyValue(s.source.CountAny)), true
	}
	return nil, false
}

func (s *GeoSearchQueryClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Member":     node.NewProperty(nil, "Member", "public", true, data.NewAnyValue(nil)),
		"Longitude":  node.NewProperty(nil, "Longitude", "public", true, data.NewAnyValue(nil)),
		"Latitude":   node.NewProperty(nil, "Latitude", "public", true, data.NewAnyValue(nil)),
		"Radius":     node.NewProperty(nil, "Radius", "public", true, data.NewAnyValue(nil)),
		"RadiusUnit": node.NewProperty(nil, "RadiusUnit", "public", true, data.NewAnyValue(nil)),
		"BoxWidth":   node.NewProperty(nil, "BoxWidth", "public", true, data.NewAnyValue(nil)),
		"BoxHeight":  node.NewProperty(nil, "BoxHeight", "public", true, data.NewAnyValue(nil)),
		"BoxUnit":    node.NewProperty(nil, "BoxUnit", "public", true, data.NewAnyValue(nil)),
		"Sort":       node.NewProperty(nil, "Sort", "public", true, data.NewAnyValue(nil)),
		"Count":      node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(nil)),
		"CountAny":   node.NewProperty(nil, "CountAny", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *GeoSearchQueryClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Member":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Member = val
		return nil
	case "Longitude":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Longitude = val
		return nil
	case "Latitude":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Latitude = val
		return nil
	case "Radius":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Radius = val
		return nil
	case "RadiusUnit":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.RadiusUnit = val
		return nil
	case "BoxWidth":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.BoxWidth = val
		return nil
	case "BoxHeight":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.BoxHeight = val
		return nil
	case "BoxUnit":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.BoxUnit = val
		return nil
	case "Sort":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Sort = val
		return nil
	case "Count":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Count = val
		return nil
	case "CountAny":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.CountAny = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
