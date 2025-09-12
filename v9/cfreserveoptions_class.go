package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewCFReserveOptionsClass() data.ClassStmt {
	return &CFReserveOptionsClass{
		source: nil,
	}
}

func NewCFReserveOptionsClassFrom(source *v9src.CFReserveOptions) data.ClassStmt {
	return &CFReserveOptionsClass{
		source: source,
	}
}

type CFReserveOptionsClass struct {
	node.Node
	source *v9src.CFReserveOptions
}

func (s *CFReserveOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewCFReserveOptionsClassFrom(&v9src.CFReserveOptions{}), ctx.CreateBaseContext()), nil
}

func (s *CFReserveOptionsClass) GetName() string         { return "redis\\CFReserveOptions" }
func (s *CFReserveOptionsClass) GetExtend() *string      { return nil }
func (s *CFReserveOptionsClass) GetImplements() []string { return nil }
func (s *CFReserveOptionsClass) AsString() string        { return "CFReserveOptions{}" }
func (s *CFReserveOptionsClass) GetSource() any          { return s.source }
func (s *CFReserveOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *CFReserveOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *CFReserveOptionsClass) GetConstruct() data.Method { return nil }

func (s *CFReserveOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Capacity":
		return node.NewProperty(nil, "Capacity", "public", true, data.NewAnyValue(s.source.Capacity)), true
	case "BucketSize":
		return node.NewProperty(nil, "BucketSize", "public", true, data.NewAnyValue(s.source.BucketSize)), true
	case "MaxIterations":
		return node.NewProperty(nil, "MaxIterations", "public", true, data.NewAnyValue(s.source.MaxIterations)), true
	case "Expansion":
		return node.NewProperty(nil, "Expansion", "public", true, data.NewAnyValue(s.source.Expansion)), true
	}
	return nil, false
}

func (s *CFReserveOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Capacity":      node.NewProperty(nil, "Capacity", "public", true, data.NewAnyValue(nil)),
		"BucketSize":    node.NewProperty(nil, "BucketSize", "public", true, data.NewAnyValue(nil)),
		"MaxIterations": node.NewProperty(nil, "MaxIterations", "public", true, data.NewAnyValue(nil)),
		"Expansion":     node.NewProperty(nil, "Expansion", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *CFReserveOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Capacity":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Capacity = val
		return nil
	case "BucketSize":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.BucketSize = val
		return nil
	case "MaxIterations":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MaxIterations = val
		return nil
	case "Expansion":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Expansion = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
