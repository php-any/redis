package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewZStoreClass() data.ClassStmt {
	return &ZStoreClass{
		source: nil,
	}
}

func NewZStoreClassFrom(source *v9src.ZStore) data.ClassStmt {
	return &ZStoreClass{
		source: source,
	}
}

type ZStoreClass struct {
	node.Node
	source *v9src.ZStore
}

func (s *ZStoreClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewZStoreClassFrom(&v9src.ZStore{}), ctx.CreateBaseContext()), nil
}

func (s *ZStoreClass) GetName() string         { return "redis\\ZStore" }
func (s *ZStoreClass) GetExtend() *string      { return nil }
func (s *ZStoreClass) GetImplements() []string { return nil }
func (s *ZStoreClass) AsString() string        { return "ZStore{}" }
func (s *ZStoreClass) GetSource() any          { return s.source }
func (s *ZStoreClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *ZStoreClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *ZStoreClass) GetConstruct() data.Method { return nil }

func (s *ZStoreClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Keys":
		return node.NewProperty(nil, "Keys", "public", true, data.NewAnyValue(s.source.Keys)), true
	case "Weights":
		return node.NewProperty(nil, "Weights", "public", true, data.NewAnyValue(s.source.Weights)), true
	case "Aggregate":
		return node.NewProperty(nil, "Aggregate", "public", true, data.NewAnyValue(s.source.Aggregate)), true
	}
	return nil, false
}

func (s *ZStoreClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Keys":      node.NewProperty(nil, "Keys", "public", true, data.NewAnyValue(nil)),
		"Weights":   node.NewProperty(nil, "Weights", "public", true, data.NewAnyValue(nil)),
		"Aggregate": node.NewProperty(nil, "Aggregate", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *ZStoreClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Keys":
		val, err := utils.Convert[[]string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Keys = val
		return nil
	case "Weights":
		val, err := utils.Convert[[]float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Weights = val
		return nil
	case "Aggregate":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Aggregate = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
