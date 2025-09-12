package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

func NewXClaimArgsClass() data.ClassStmt {
	return &XClaimArgsClass{
		source: nil,
	}
}

func NewXClaimArgsClassFrom(source *v9src.XClaimArgs) data.ClassStmt {
	return &XClaimArgsClass{
		source: source,
	}
}

type XClaimArgsClass struct {
	node.Node
	source *v9src.XClaimArgs
}

func (s *XClaimArgsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXClaimArgsClassFrom(&v9src.XClaimArgs{}), ctx.CreateBaseContext()), nil
}

func (s *XClaimArgsClass) GetName() string         { return "redis\\XClaimArgs" }
func (s *XClaimArgsClass) GetExtend() *string      { return nil }
func (s *XClaimArgsClass) GetImplements() []string { return nil }
func (s *XClaimArgsClass) AsString() string        { return "XClaimArgs{}" }
func (s *XClaimArgsClass) GetSource() any          { return s.source }
func (s *XClaimArgsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *XClaimArgsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *XClaimArgsClass) GetConstruct() data.Method { return nil }

func (s *XClaimArgsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Stream":
		return node.NewProperty(nil, "Stream", "public", true, data.NewAnyValue(s.source.Stream)), true
	case "Group":
		return node.NewProperty(nil, "Group", "public", true, data.NewAnyValue(s.source.Group)), true
	case "Consumer":
		return node.NewProperty(nil, "Consumer", "public", true, data.NewAnyValue(s.source.Consumer)), true
	case "MinIdle":
		return node.NewProperty(nil, "MinIdle", "public", true, data.NewAnyValue(s.source.MinIdle)), true
	case "Messages":
		return node.NewProperty(nil, "Messages", "public", true, data.NewAnyValue(s.source.Messages)), true
	}
	return nil, false
}

func (s *XClaimArgsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Stream":   node.NewProperty(nil, "Stream", "public", true, data.NewAnyValue(nil)),
		"Group":    node.NewProperty(nil, "Group", "public", true, data.NewAnyValue(nil)),
		"Consumer": node.NewProperty(nil, "Consumer", "public", true, data.NewAnyValue(nil)),
		"MinIdle":  node.NewProperty(nil, "MinIdle", "public", true, data.NewAnyValue(nil)),
		"Messages": node.NewProperty(nil, "Messages", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *XClaimArgsClass) SetProperty(name string, value data.Value) data.Control {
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
	case "Consumer":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Consumer = val
		return nil
	case "MinIdle":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MinIdle = val
		return nil
	case "Messages":
		val, err := utils.Convert[[]string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Messages = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
