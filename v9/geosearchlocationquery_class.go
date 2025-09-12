package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewGeoSearchLocationQueryClass() data.ClassStmt {
	return &GeoSearchLocationQueryClass{
		source: nil,
	}
}

func NewGeoSearchLocationQueryClassFrom(source *v9src.GeoSearchLocationQuery) data.ClassStmt {
	return &GeoSearchLocationQueryClass{
		source: source,
	}
}

type GeoSearchLocationQueryClass struct {
	node.Node
	source *v9src.GeoSearchLocationQuery
}

func (s *GeoSearchLocationQueryClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewGeoSearchLocationQueryClassFrom(&v9src.GeoSearchLocationQuery{}), ctx.CreateBaseContext()), nil
}

func (s *GeoSearchLocationQueryClass) GetName() string         { return "redis\\GeoSearchLocationQuery" }
func (s *GeoSearchLocationQueryClass) GetExtend() *string      { return nil }
func (s *GeoSearchLocationQueryClass) GetImplements() []string { return nil }
func (s *GeoSearchLocationQueryClass) AsString() string        { return "GeoSearchLocationQuery{}" }
func (s *GeoSearchLocationQueryClass) GetSource() any          { return s.source }
func (s *GeoSearchLocationQueryClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *GeoSearchLocationQueryClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *GeoSearchLocationQueryClass) GetConstruct() data.Method { return nil }

func (s *GeoSearchLocationQueryClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "GeoSearchQuery":
		return node.NewProperty(nil, "GeoSearchQuery", "public", true, data.NewAnyValue(s.source.GeoSearchQuery)), true
	case "WithCoord":
		return node.NewProperty(nil, "WithCoord", "public", true, data.NewAnyValue(s.source.WithCoord)), true
	case "WithDist":
		return node.NewProperty(nil, "WithDist", "public", true, data.NewAnyValue(s.source.WithDist)), true
	case "WithHash":
		return node.NewProperty(nil, "WithHash", "public", true, data.NewAnyValue(s.source.WithHash)), true
	}
	return nil, false
}

func (s *GeoSearchLocationQueryClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"GeoSearchQuery": node.NewProperty(nil, "GeoSearchQuery", "public", true, data.NewAnyValue(nil)),
		"WithCoord":      node.NewProperty(nil, "WithCoord", "public", true, data.NewAnyValue(nil)),
		"WithDist":       node.NewProperty(nil, "WithDist", "public", true, data.NewAnyValue(nil)),
		"WithHash":       node.NewProperty(nil, "WithHash", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *GeoSearchLocationQueryClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "GeoSearchQuery":
		val, err := utils.Convert[v9src.GeoSearchQuery](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.GeoSearchQuery = val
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
	case "WithHash":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WithHash = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
