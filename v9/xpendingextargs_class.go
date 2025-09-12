package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

func NewXPendingExtArgsClass() data.ClassStmt {
	return &XPendingExtArgsClass{
		source: nil,
	}
}

func NewXPendingExtArgsClassFrom(source *v9src.XPendingExtArgs) data.ClassStmt {
	return &XPendingExtArgsClass{
		source: source,
	}
}

type XPendingExtArgsClass struct {
	node.Node
	source *v9src.XPendingExtArgs
}

func (s *XPendingExtArgsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXPendingExtArgsClassFrom(&v9src.XPendingExtArgs{}), ctx.CreateBaseContext()), nil
}

func (s *XPendingExtArgsClass) GetName() string         { return "redis\\XPendingExtArgs" }
func (s *XPendingExtArgsClass) GetExtend() *string      { return nil }
func (s *XPendingExtArgsClass) GetImplements() []string { return nil }
func (s *XPendingExtArgsClass) AsString() string        { return "XPendingExtArgs{}" }
func (s *XPendingExtArgsClass) GetSource() any          { return s.source }
func (s *XPendingExtArgsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *XPendingExtArgsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *XPendingExtArgsClass) GetConstruct() data.Method { return nil }

func (s *XPendingExtArgsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Stream":
		return node.NewProperty(nil, "Stream", "public", true, data.NewAnyValue(s.source.Stream)), true
	case "Group":
		return node.NewProperty(nil, "Group", "public", true, data.NewAnyValue(s.source.Group)), true
	case "Idle":
		return node.NewProperty(nil, "Idle", "public", true, data.NewAnyValue(s.source.Idle)), true
	case "Start":
		return node.NewProperty(nil, "Start", "public", true, data.NewAnyValue(s.source.Start)), true
	case "End":
		return node.NewProperty(nil, "End", "public", true, data.NewAnyValue(s.source.End)), true
	case "Count":
		return node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(s.source.Count)), true
	case "Consumer":
		return node.NewProperty(nil, "Consumer", "public", true, data.NewAnyValue(s.source.Consumer)), true
	}
	return nil, false
}

func (s *XPendingExtArgsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Stream":   node.NewProperty(nil, "Stream", "public", true, data.NewAnyValue(nil)),
		"Group":    node.NewProperty(nil, "Group", "public", true, data.NewAnyValue(nil)),
		"Idle":     node.NewProperty(nil, "Idle", "public", true, data.NewAnyValue(nil)),
		"Start":    node.NewProperty(nil, "Start", "public", true, data.NewAnyValue(nil)),
		"End":      node.NewProperty(nil, "End", "public", true, data.NewAnyValue(nil)),
		"Count":    node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(nil)),
		"Consumer": node.NewProperty(nil, "Consumer", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *XPendingExtArgsClass) SetProperty(name string, value data.Value) data.Control {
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
	case "Group":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Group = val
		return nil
	case "Idle":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Idle = val
		return nil
	case "Start":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Start = val
		return nil
	case "End":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.End = val
		return nil
	case "Count":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Count = val
		return nil
	case "Consumer":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Consumer = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
