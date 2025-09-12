package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewGeoSearchStoreQueryClass() data.ClassStmt {
	return &GeoSearchStoreQueryClass{
		source: nil,
	}
}

func NewGeoSearchStoreQueryClassFrom(source *v9src.GeoSearchStoreQuery) data.ClassStmt {
	return &GeoSearchStoreQueryClass{
		source: source,
	}
}

type GeoSearchStoreQueryClass struct {
	node.Node
	source *v9src.GeoSearchStoreQuery
}

func (s *GeoSearchStoreQueryClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewGeoSearchStoreQueryClassFrom(&v9src.GeoSearchStoreQuery{}), ctx.CreateBaseContext()), nil
}

func (s *GeoSearchStoreQueryClass) GetName() string         { return "redis\\GeoSearchStoreQuery" }
func (s *GeoSearchStoreQueryClass) GetExtend() *string      { return nil }
func (s *GeoSearchStoreQueryClass) GetImplements() []string { return nil }
func (s *GeoSearchStoreQueryClass) AsString() string        { return "GeoSearchStoreQuery{}" }
func (s *GeoSearchStoreQueryClass) GetSource() any          { return s.source }
func (s *GeoSearchStoreQueryClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *GeoSearchStoreQueryClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *GeoSearchStoreQueryClass) GetConstruct() data.Method { return nil }

func (s *GeoSearchStoreQueryClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "GeoSearchQuery":
		return node.NewProperty(nil, "GeoSearchQuery", "public", true, data.NewAnyValue(s.source.GeoSearchQuery)), true
	case "StoreDist":
		return node.NewProperty(nil, "StoreDist", "public", true, data.NewAnyValue(s.source.StoreDist)), true
	}
	return nil, false
}

func (s *GeoSearchStoreQueryClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"GeoSearchQuery": node.NewProperty(nil, "GeoSearchQuery", "public", true, data.NewAnyValue(nil)),
		"StoreDist":      node.NewProperty(nil, "StoreDist", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *GeoSearchStoreQueryClass) SetProperty(name string, value data.Value) data.Control {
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
	case "StoreDist":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.StoreDist = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
