package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTSMGetOptionsClass() data.ClassStmt {
	return &TSMGetOptionsClass{
		source: nil,
	}
}

func NewTSMGetOptionsClassFrom(source *v9src.TSMGetOptions) data.ClassStmt {
	return &TSMGetOptionsClass{
		source: source,
	}
}

type TSMGetOptionsClass struct {
	node.Node
	source *v9src.TSMGetOptions
}

func (s *TSMGetOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTSMGetOptionsClassFrom(&v9src.TSMGetOptions{}), ctx.CreateBaseContext()), nil
}

func (s *TSMGetOptionsClass) GetName() string         { return "redis\\TSMGetOptions" }
func (s *TSMGetOptionsClass) GetExtend() *string      { return nil }
func (s *TSMGetOptionsClass) GetImplements() []string { return nil }
func (s *TSMGetOptionsClass) AsString() string        { return "TSMGetOptions{}" }
func (s *TSMGetOptionsClass) GetSource() any          { return s.source }
func (s *TSMGetOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *TSMGetOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *TSMGetOptionsClass) GetConstruct() data.Method { return nil }

func (s *TSMGetOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Latest":
		return node.NewProperty(nil, "Latest", "public", true, data.NewAnyValue(s.source.Latest)), true
	case "WithLabels":
		return node.NewProperty(nil, "WithLabels", "public", true, data.NewAnyValue(s.source.WithLabels)), true
	case "SelectedLabels":
		return node.NewProperty(nil, "SelectedLabels", "public", true, data.NewAnyValue(s.source.SelectedLabels)), true
	}
	return nil, false
}

func (s *TSMGetOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Latest":         node.NewProperty(nil, "Latest", "public", true, data.NewAnyValue(nil)),
		"WithLabels":     node.NewProperty(nil, "WithLabels", "public", true, data.NewAnyValue(nil)),
		"SelectedLabels": node.NewProperty(nil, "SelectedLabels", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *TSMGetOptionsClass) SetProperty(name string, value data.Value) data.Control {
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
	case "WithLabels":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WithLabels = val
		return nil
	case "SelectedLabels":
		val, err := utils.Convert[[]interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.SelectedLabels = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
