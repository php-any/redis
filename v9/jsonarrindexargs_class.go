package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewJSONArrIndexArgsClass() data.ClassStmt {
	return &JSONArrIndexArgsClass{
		source: nil,
	}
}

func NewJSONArrIndexArgsClassFrom(source *v9src.JSONArrIndexArgs) data.ClassStmt {
	return &JSONArrIndexArgsClass{
		source: source,
	}
}

type JSONArrIndexArgsClass struct {
	node.Node
	source *v9src.JSONArrIndexArgs
}

func (s *JSONArrIndexArgsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewJSONArrIndexArgsClassFrom(&v9src.JSONArrIndexArgs{}), ctx.CreateBaseContext()), nil
}

func (s *JSONArrIndexArgsClass) GetName() string         { return "redis\\JSONArrIndexArgs" }
func (s *JSONArrIndexArgsClass) GetExtend() *string      { return nil }
func (s *JSONArrIndexArgsClass) GetImplements() []string { return nil }
func (s *JSONArrIndexArgsClass) AsString() string        { return "JSONArrIndexArgs{}" }
func (s *JSONArrIndexArgsClass) GetSource() any          { return s.source }
func (s *JSONArrIndexArgsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *JSONArrIndexArgsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *JSONArrIndexArgsClass) GetConstruct() data.Method { return nil }

func (s *JSONArrIndexArgsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Start":
		return node.NewProperty(nil, "Start", "public", true, data.NewAnyValue(s.source.Start)), true
	case "Stop":
		return node.NewProperty(nil, "Stop", "public", true, data.NewAnyValue(s.source.Stop)), true
	}
	return nil, false
}

func (s *JSONArrIndexArgsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Start": node.NewProperty(nil, "Start", "public", true, data.NewAnyValue(nil)),
		"Stop":  node.NewProperty(nil, "Stop", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *JSONArrIndexArgsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Start":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Start = val
		return nil
	case "Stop":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		converted := new(int)
		*converted = val
		s.source.Stop = converted
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
