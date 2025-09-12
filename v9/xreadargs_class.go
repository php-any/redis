package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

func NewXReadArgsClass() data.ClassStmt {
	return &XReadArgsClass{
		source: nil,
	}
}

func NewXReadArgsClassFrom(source *v9src.XReadArgs) data.ClassStmt {
	return &XReadArgsClass{
		source: source,
	}
}

type XReadArgsClass struct {
	node.Node
	source *v9src.XReadArgs
}

func (s *XReadArgsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXReadArgsClassFrom(&v9src.XReadArgs{}), ctx.CreateBaseContext()), nil
}

func (s *XReadArgsClass) GetName() string         { return "redis\\XReadArgs" }
func (s *XReadArgsClass) GetExtend() *string      { return nil }
func (s *XReadArgsClass) GetImplements() []string { return nil }
func (s *XReadArgsClass) AsString() string        { return "XReadArgs{}" }
func (s *XReadArgsClass) GetSource() any          { return s.source }
func (s *XReadArgsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *XReadArgsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *XReadArgsClass) GetConstruct() data.Method { return nil }

func (s *XReadArgsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Streams":
		return node.NewProperty(nil, "Streams", "public", true, data.NewAnyValue(s.source.Streams)), true
	case "Count":
		return node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(s.source.Count)), true
	case "Block":
		return node.NewProperty(nil, "Block", "public", true, data.NewAnyValue(s.source.Block)), true
	case "ID":
		return node.NewProperty(nil, "ID", "public", true, data.NewAnyValue(s.source.ID)), true
	}
	return nil, false
}

func (s *XReadArgsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Streams": node.NewProperty(nil, "Streams", "public", true, data.NewAnyValue(nil)),
		"Count":   node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(nil)),
		"Block":   node.NewProperty(nil, "Block", "public", true, data.NewAnyValue(nil)),
		"ID":      node.NewProperty(nil, "ID", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *XReadArgsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Streams":
		val, err := utils.Convert[[]string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Streams = val
		return nil
	case "Count":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Count = val
		return nil
	case "Block":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Block = val
		return nil
	case "ID":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ID = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
