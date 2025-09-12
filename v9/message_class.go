package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewMessageClass() data.ClassStmt {
	return &MessageClass{
		source: nil,
		string: &MessageStringMethod{source: nil},
	}
}

func NewMessageClassFrom(source *v9src.Message) data.ClassStmt {
	return &MessageClass{
		source: source,
		string: &MessageStringMethod{source: source},
	}
}

type MessageClass struct {
	node.Node
	source *v9src.Message
	string data.Method
}

func (s *MessageClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewMessageClassFrom(&v9src.Message{}), ctx.CreateBaseContext()), nil
}

func (s *MessageClass) GetName() string         { return "redis\\Message" }
func (s *MessageClass) GetExtend() *string      { return nil }
func (s *MessageClass) GetImplements() []string { return nil }
func (s *MessageClass) AsString() string        { return "Message{}" }
func (s *MessageClass) GetSource() any          { return s.source }
func (s *MessageClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "string":
		return s.string, true
	}
	return nil, false
}

func (s *MessageClass) GetMethods() []data.Method {
	return []data.Method{
		s.string,
	}
}

func (s *MessageClass) GetConstruct() data.Method { return nil }

func (s *MessageClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Channel":
		return node.NewProperty(nil, "Channel", "public", true, data.NewAnyValue(s.source.Channel)), true
	case "Pattern":
		return node.NewProperty(nil, "Pattern", "public", true, data.NewAnyValue(s.source.Pattern)), true
	case "Payload":
		return node.NewProperty(nil, "Payload", "public", true, data.NewAnyValue(s.source.Payload)), true
	case "PayloadSlice":
		return node.NewProperty(nil, "PayloadSlice", "public", true, data.NewAnyValue(s.source.PayloadSlice)), true
	}
	return nil, false
}

func (s *MessageClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Channel":      node.NewProperty(nil, "Channel", "public", true, data.NewAnyValue(nil)),
		"Pattern":      node.NewProperty(nil, "Pattern", "public", true, data.NewAnyValue(nil)),
		"Payload":      node.NewProperty(nil, "Payload", "public", true, data.NewAnyValue(nil)),
		"PayloadSlice": node.NewProperty(nil, "PayloadSlice", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *MessageClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Channel":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Channel = val
		return nil
	case "Pattern":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Pattern = val
		return nil
	case "Payload":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Payload = val
		return nil
	case "PayloadSlice":
		val, err := utils.Convert[[]string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.PayloadSlice = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
