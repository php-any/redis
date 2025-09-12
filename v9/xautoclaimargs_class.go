package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

func NewXAutoClaimArgsClass() data.ClassStmt {
	return &XAutoClaimArgsClass{
		source: nil,
	}
}

func NewXAutoClaimArgsClassFrom(source *v9src.XAutoClaimArgs) data.ClassStmt {
	return &XAutoClaimArgsClass{
		source: source,
	}
}

type XAutoClaimArgsClass struct {
	node.Node
	source *v9src.XAutoClaimArgs
}

func (s *XAutoClaimArgsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXAutoClaimArgsClassFrom(&v9src.XAutoClaimArgs{}), ctx.CreateBaseContext()), nil
}

func (s *XAutoClaimArgsClass) GetName() string         { return "redis\\XAutoClaimArgs" }
func (s *XAutoClaimArgsClass) GetExtend() *string      { return nil }
func (s *XAutoClaimArgsClass) GetImplements() []string { return nil }
func (s *XAutoClaimArgsClass) AsString() string        { return "XAutoClaimArgs{}" }
func (s *XAutoClaimArgsClass) GetSource() any          { return s.source }
func (s *XAutoClaimArgsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *XAutoClaimArgsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *XAutoClaimArgsClass) GetConstruct() data.Method { return nil }

func (s *XAutoClaimArgsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Stream":
		return node.NewProperty(nil, "Stream", "public", true, data.NewAnyValue(s.source.Stream)), true
	case "Group":
		return node.NewProperty(nil, "Group", "public", true, data.NewAnyValue(s.source.Group)), true
	case "MinIdle":
		return node.NewProperty(nil, "MinIdle", "public", true, data.NewAnyValue(s.source.MinIdle)), true
	case "Start":
		return node.NewProperty(nil, "Start", "public", true, data.NewAnyValue(s.source.Start)), true
	case "Count":
		return node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(s.source.Count)), true
	case "Consumer":
		return node.NewProperty(nil, "Consumer", "public", true, data.NewAnyValue(s.source.Consumer)), true
	}
	return nil, false
}

func (s *XAutoClaimArgsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Stream":   node.NewProperty(nil, "Stream", "public", true, data.NewAnyValue(nil)),
		"Group":    node.NewProperty(nil, "Group", "public", true, data.NewAnyValue(nil)),
		"MinIdle":  node.NewProperty(nil, "MinIdle", "public", true, data.NewAnyValue(nil)),
		"Start":    node.NewProperty(nil, "Start", "public", true, data.NewAnyValue(nil)),
		"Count":    node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(nil)),
		"Consumer": node.NewProperty(nil, "Consumer", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *XAutoClaimArgsClass) SetProperty(name string, value data.Value) data.Control {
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
	case "MinIdle":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MinIdle = val
		return nil
	case "Start":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Start = val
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
