package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXAddArgsClass() data.ClassStmt {
	return &XAddArgsClass{
		source: nil,
	}
}

func NewXAddArgsClassFrom(source *v9src.XAddArgs) data.ClassStmt {
	return &XAddArgsClass{
		source: source,
	}
}

type XAddArgsClass struct {
	node.Node
	source *v9src.XAddArgs
}

func (s *XAddArgsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXAddArgsClassFrom(&v9src.XAddArgs{}), ctx.CreateBaseContext()), nil
}

func (s *XAddArgsClass) GetName() string         { return "redis\\XAddArgs" }
func (s *XAddArgsClass) GetExtend() *string      { return nil }
func (s *XAddArgsClass) GetImplements() []string { return nil }
func (s *XAddArgsClass) AsString() string        { return "XAddArgs{}" }
func (s *XAddArgsClass) GetSource() any          { return s.source }
func (s *XAddArgsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *XAddArgsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *XAddArgsClass) GetConstruct() data.Method { return nil }

func (s *XAddArgsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Stream":
		return node.NewProperty(nil, "Stream", "public", true, data.NewAnyValue(s.source.Stream)), true
	case "NoMkStream":
		return node.NewProperty(nil, "NoMkStream", "public", true, data.NewAnyValue(s.source.NoMkStream)), true
	case "MaxLen":
		return node.NewProperty(nil, "MaxLen", "public", true, data.NewAnyValue(s.source.MaxLen)), true
	case "MinID":
		return node.NewProperty(nil, "MinID", "public", true, data.NewAnyValue(s.source.MinID)), true
	case "Approx":
		return node.NewProperty(nil, "Approx", "public", true, data.NewAnyValue(s.source.Approx)), true
	case "Limit":
		return node.NewProperty(nil, "Limit", "public", true, data.NewAnyValue(s.source.Limit)), true
	case "Mode":
		return node.NewProperty(nil, "Mode", "public", true, data.NewAnyValue(s.source.Mode)), true
	case "ID":
		return node.NewProperty(nil, "ID", "public", true, data.NewAnyValue(s.source.ID)), true
	case "Values":
		return node.NewProperty(nil, "Values", "public", true, data.NewAnyValue(s.source.Values)), true
	}
	return nil, false
}

func (s *XAddArgsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Stream":     node.NewProperty(nil, "Stream", "public", true, data.NewAnyValue(nil)),
		"NoMkStream": node.NewProperty(nil, "NoMkStream", "public", true, data.NewAnyValue(nil)),
		"MaxLen":     node.NewProperty(nil, "MaxLen", "public", true, data.NewAnyValue(nil)),
		"MinID":      node.NewProperty(nil, "MinID", "public", true, data.NewAnyValue(nil)),
		"Approx":     node.NewProperty(nil, "Approx", "public", true, data.NewAnyValue(nil)),
		"Limit":      node.NewProperty(nil, "Limit", "public", true, data.NewAnyValue(nil)),
		"Mode":       node.NewProperty(nil, "Mode", "public", true, data.NewAnyValue(nil)),
		"ID":         node.NewProperty(nil, "ID", "public", true, data.NewAnyValue(nil)),
		"Values":     node.NewProperty(nil, "Values", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *XAddArgsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Stream":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Stream = val
		return nil
	case "NoMkStream":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NoMkStream = val
		return nil
	case "MaxLen":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MaxLen = val
		return nil
	case "MinID":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MinID = val
		return nil
	case "Approx":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Approx = val
		return nil
	case "Limit":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Limit = val
		return nil
	case "Mode":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Mode = val
		return nil
	case "ID":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ID = val
		return nil
	case "Values":
		val, err := utils.Convert[interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Values = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
