package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewSortClass() data.ClassStmt {
	return &SortClass{
		source: nil,
	}
}

func NewSortClassFrom(source *v9src.Sort) data.ClassStmt {
	return &SortClass{
		source: source,
	}
}

type SortClass struct {
	node.Node
	source *v9src.Sort
}

func (s *SortClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewSortClassFrom(&v9src.Sort{}), ctx.CreateBaseContext()), nil
}

func (s *SortClass) GetName() string         { return "redis\\Sort" }
func (s *SortClass) GetExtend() *string      { return nil }
func (s *SortClass) GetImplements() []string { return nil }
func (s *SortClass) AsString() string        { return "Sort{}" }
func (s *SortClass) GetSource() any          { return s.source }
func (s *SortClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *SortClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *SortClass) GetConstruct() data.Method { return nil }

func (s *SortClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "By":
		return node.NewProperty(nil, "By", "public", true, data.NewAnyValue(s.source.By)), true
	case "Offset":
		return node.NewProperty(nil, "Offset", "public", true, data.NewAnyValue(s.source.Offset)), true
	case "Count":
		return node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(s.source.Count)), true
	case "Get":
		return node.NewProperty(nil, "Get", "public", true, data.NewAnyValue(s.source.Get)), true
	case "Order":
		return node.NewProperty(nil, "Order", "public", true, data.NewAnyValue(s.source.Order)), true
	case "Alpha":
		return node.NewProperty(nil, "Alpha", "public", true, data.NewAnyValue(s.source.Alpha)), true
	}
	return nil, false
}

func (s *SortClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"By":     node.NewProperty(nil, "By", "public", true, data.NewAnyValue(nil)),
		"Offset": node.NewProperty(nil, "Offset", "public", true, data.NewAnyValue(nil)),
		"Count":  node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(nil)),
		"Get":    node.NewProperty(nil, "Get", "public", true, data.NewAnyValue(nil)),
		"Order":  node.NewProperty(nil, "Order", "public", true, data.NewAnyValue(nil)),
		"Alpha":  node.NewProperty(nil, "Alpha", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *SortClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "By":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.By = val
		return nil
	case "Offset":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Offset = val
		return nil
	case "Count":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Count = val
		return nil
	case "Get":
		val, err := utils.Convert[[]string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Get = val
		return nil
	case "Order":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Order = val
		return nil
	case "Alpha":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Alpha = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
