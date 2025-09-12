package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

func NewXReadGroupArgsClass() data.ClassStmt {
	return &XReadGroupArgsClass{
		source: nil,
	}
}

func NewXReadGroupArgsClassFrom(source *v9src.XReadGroupArgs) data.ClassStmt {
	return &XReadGroupArgsClass{
		source: source,
	}
}

type XReadGroupArgsClass struct {
	node.Node
	source *v9src.XReadGroupArgs
}

func (s *XReadGroupArgsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXReadGroupArgsClassFrom(&v9src.XReadGroupArgs{}), ctx.CreateBaseContext()), nil
}

func (s *XReadGroupArgsClass) GetName() string         { return "redis\\XReadGroupArgs" }
func (s *XReadGroupArgsClass) GetExtend() *string      { return nil }
func (s *XReadGroupArgsClass) GetImplements() []string { return nil }
func (s *XReadGroupArgsClass) AsString() string        { return "XReadGroupArgs{}" }
func (s *XReadGroupArgsClass) GetSource() any          { return s.source }
func (s *XReadGroupArgsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *XReadGroupArgsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *XReadGroupArgsClass) GetConstruct() data.Method { return nil }

func (s *XReadGroupArgsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Group":
		return node.NewProperty(nil, "Group", "public", true, data.NewAnyValue(s.source.Group)), true
	case "Consumer":
		return node.NewProperty(nil, "Consumer", "public", true, data.NewAnyValue(s.source.Consumer)), true
	case "Streams":
		return node.NewProperty(nil, "Streams", "public", true, data.NewAnyValue(s.source.Streams)), true
	case "Count":
		return node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(s.source.Count)), true
	case "Block":
		return node.NewProperty(nil, "Block", "public", true, data.NewAnyValue(s.source.Block)), true
	case "NoAck":
		return node.NewProperty(nil, "NoAck", "public", true, data.NewAnyValue(s.source.NoAck)), true
	}
	return nil, false
}

func (s *XReadGroupArgsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Group":    node.NewProperty(nil, "Group", "public", true, data.NewAnyValue(nil)),
		"Consumer": node.NewProperty(nil, "Consumer", "public", true, data.NewAnyValue(nil)),
		"Streams":  node.NewProperty(nil, "Streams", "public", true, data.NewAnyValue(nil)),
		"Count":    node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(nil)),
		"Block":    node.NewProperty(nil, "Block", "public", true, data.NewAnyValue(nil)),
		"NoAck":    node.NewProperty(nil, "NoAck", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *XReadGroupArgsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Group":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Group = val
		return nil
	case "Consumer":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Consumer = val
		return nil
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
	case "NoAck":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NoAck = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
