package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewJSONArrTrimArgsClass() data.ClassStmt {
	return &JSONArrTrimArgsClass{
		source: nil,
	}
}

func NewJSONArrTrimArgsClassFrom(source *v9src.JSONArrTrimArgs) data.ClassStmt {
	return &JSONArrTrimArgsClass{
		source: source,
	}
}

type JSONArrTrimArgsClass struct {
	node.Node
	source *v9src.JSONArrTrimArgs
}

func (s *JSONArrTrimArgsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewJSONArrTrimArgsClassFrom(&v9src.JSONArrTrimArgs{}), ctx.CreateBaseContext()), nil
}

func (s *JSONArrTrimArgsClass) GetName() string         { return "redis\\JSONArrTrimArgs" }
func (s *JSONArrTrimArgsClass) GetExtend() *string      { return nil }
func (s *JSONArrTrimArgsClass) GetImplements() []string { return nil }
func (s *JSONArrTrimArgsClass) AsString() string        { return "JSONArrTrimArgs{}" }
func (s *JSONArrTrimArgsClass) GetSource() any          { return s.source }
func (s *JSONArrTrimArgsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *JSONArrTrimArgsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *JSONArrTrimArgsClass) GetConstruct() data.Method { return nil }

func (s *JSONArrTrimArgsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Start":
		return node.NewProperty(nil, "Start", "public", true, data.NewAnyValue(s.source.Start)), true
	case "Stop":
		return node.NewProperty(nil, "Stop", "public", true, data.NewAnyValue(s.source.Stop)), true
	}
	return nil, false
}

func (s *JSONArrTrimArgsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Start": node.NewProperty(nil, "Start", "public", true, data.NewAnyValue(nil)),
		"Stop":  node.NewProperty(nil, "Stop", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *JSONArrTrimArgsClass) SetProperty(name string, value data.Value) data.Control {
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
