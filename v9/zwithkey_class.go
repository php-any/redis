package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewZWithKeyClass() data.ClassStmt {
	return &ZWithKeyClass{
		source: nil,
	}
}

func NewZWithKeyClassFrom(source *v9src.ZWithKey) data.ClassStmt {
	return &ZWithKeyClass{
		source: source,
	}
}

type ZWithKeyClass struct {
	node.Node
	source *v9src.ZWithKey
}

func (s *ZWithKeyClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewZWithKeyClassFrom(&v9src.ZWithKey{}), ctx.CreateBaseContext()), nil
}

func (s *ZWithKeyClass) GetName() string         { return "redis\\ZWithKey" }
func (s *ZWithKeyClass) GetExtend() *string      { return nil }
func (s *ZWithKeyClass) GetImplements() []string { return nil }
func (s *ZWithKeyClass) AsString() string        { return "ZWithKey{}" }
func (s *ZWithKeyClass) GetSource() any          { return s.source }
func (s *ZWithKeyClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *ZWithKeyClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *ZWithKeyClass) GetConstruct() data.Method { return nil }

func (s *ZWithKeyClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Z":
		return node.NewProperty(nil, "Z", "public", true, data.NewAnyValue(s.source.Z)), true
	case "Key":
		return node.NewProperty(nil, "Key", "public", true, data.NewAnyValue(s.source.Key)), true
	}
	return nil, false
}

func (s *ZWithKeyClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Z":   node.NewProperty(nil, "Z", "public", true, data.NewAnyValue(nil)),
		"Key": node.NewProperty(nil, "Key", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *ZWithKeyClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Z":
		val, err := utils.Convert[v9src.Z](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Z = val
		return nil
	case "Key":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Key = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
