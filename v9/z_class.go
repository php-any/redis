package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewZClass() data.ClassStmt {
	return &ZClass{
		source: nil,
	}
}

func NewZClassFrom(source *v9src.Z) data.ClassStmt {
	return &ZClass{
		source: source,
	}
}

type ZClass struct {
	node.Node
	source *v9src.Z
}

func (s *ZClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewZClassFrom(&v9src.Z{}), ctx.CreateBaseContext()), nil
}

func (s *ZClass) GetName() string         { return "redis\\Z" }
func (s *ZClass) GetExtend() *string      { return nil }
func (s *ZClass) GetImplements() []string { return nil }
func (s *ZClass) AsString() string        { return "Z{}" }
func (s *ZClass) GetSource() any          { return s.source }
func (s *ZClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *ZClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *ZClass) GetConstruct() data.Method { return nil }

func (s *ZClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Score":
		return node.NewProperty(nil, "Score", "public", true, data.NewAnyValue(s.source.Score)), true
	case "Member":
		return node.NewProperty(nil, "Member", "public", true, data.NewAnyValue(s.source.Member)), true
	}
	return nil, false
}

func (s *ZClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Score":  node.NewProperty(nil, "Score", "public", true, data.NewAnyValue(nil)),
		"Member": node.NewProperty(nil, "Member", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *ZClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Score":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Score = val
		return nil
	case "Member":
		val, err := utils.Convert[interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Member = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
