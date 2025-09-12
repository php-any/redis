package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTSGetOptionsClass() data.ClassStmt {
	return &TSGetOptionsClass{
		source: nil,
	}
}

func NewTSGetOptionsClassFrom(source *v9src.TSGetOptions) data.ClassStmt {
	return &TSGetOptionsClass{
		source: source,
	}
}

type TSGetOptionsClass struct {
	node.Node
	source *v9src.TSGetOptions
}

func (s *TSGetOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTSGetOptionsClassFrom(&v9src.TSGetOptions{}), ctx.CreateBaseContext()), nil
}

func (s *TSGetOptionsClass) GetName() string         { return "redis\\TSGetOptions" }
func (s *TSGetOptionsClass) GetExtend() *string      { return nil }
func (s *TSGetOptionsClass) GetImplements() []string { return nil }
func (s *TSGetOptionsClass) AsString() string        { return "TSGetOptions{}" }
func (s *TSGetOptionsClass) GetSource() any          { return s.source }
func (s *TSGetOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *TSGetOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *TSGetOptionsClass) GetConstruct() data.Method { return nil }

func (s *TSGetOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Latest":
		return node.NewProperty(nil, "Latest", "public", true, data.NewAnyValue(s.source.Latest)), true
	}
	return nil, false
}

func (s *TSGetOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Latest": node.NewProperty(nil, "Latest", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *TSGetOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Latest":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Latest = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
