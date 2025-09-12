package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewLCSMatchClass() data.ClassStmt {
	return &LCSMatchClass{
		source: nil,
	}
}

func NewLCSMatchClassFrom(source *v9src.LCSMatch) data.ClassStmt {
	return &LCSMatchClass{
		source: source,
	}
}

type LCSMatchClass struct {
	node.Node
	source *v9src.LCSMatch
}

func (s *LCSMatchClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewLCSMatchClassFrom(&v9src.LCSMatch{}), ctx.CreateBaseContext()), nil
}

func (s *LCSMatchClass) GetName() string         { return "redis\\LCSMatch" }
func (s *LCSMatchClass) GetExtend() *string      { return nil }
func (s *LCSMatchClass) GetImplements() []string { return nil }
func (s *LCSMatchClass) AsString() string        { return "LCSMatch{}" }
func (s *LCSMatchClass) GetSource() any          { return s.source }
func (s *LCSMatchClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *LCSMatchClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *LCSMatchClass) GetConstruct() data.Method { return nil }

func (s *LCSMatchClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "MatchString":
		return node.NewProperty(nil, "MatchString", "public", true, data.NewAnyValue(s.source.MatchString)), true
	case "Matches":
		return node.NewProperty(nil, "Matches", "public", true, data.NewAnyValue(s.source.Matches)), true
	case "Len":
		return node.NewProperty(nil, "Len", "public", true, data.NewAnyValue(s.source.Len)), true
	}
	return nil, false
}

func (s *LCSMatchClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"MatchString": node.NewProperty(nil, "MatchString", "public", true, data.NewAnyValue(nil)),
		"Matches":     node.NewProperty(nil, "Matches", "public", true, data.NewAnyValue(nil)),
		"Len":         node.NewProperty(nil, "Len", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *LCSMatchClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "MatchString":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MatchString = val
		return nil
	case "Matches":
		val, err := utils.Convert[[]v9src.LCSMatchedPosition](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Matches = val
		return nil
	case "Len":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Len = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
