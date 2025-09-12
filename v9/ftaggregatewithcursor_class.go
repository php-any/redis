package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTAggregateWithCursorClass() data.ClassStmt {
	return &FTAggregateWithCursorClass{
		source: nil,
	}
}

func NewFTAggregateWithCursorClassFrom(source *v9src.FTAggregateWithCursor) data.ClassStmt {
	return &FTAggregateWithCursorClass{
		source: source,
	}
}

type FTAggregateWithCursorClass struct {
	node.Node
	source *v9src.FTAggregateWithCursor
}

func (s *FTAggregateWithCursorClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTAggregateWithCursorClassFrom(&v9src.FTAggregateWithCursor{}), ctx.CreateBaseContext()), nil
}

func (s *FTAggregateWithCursorClass) GetName() string         { return "redis\\FTAggregateWithCursor" }
func (s *FTAggregateWithCursorClass) GetExtend() *string      { return nil }
func (s *FTAggregateWithCursorClass) GetImplements() []string { return nil }
func (s *FTAggregateWithCursorClass) AsString() string        { return "FTAggregateWithCursor{}" }
func (s *FTAggregateWithCursorClass) GetSource() any          { return s.source }
func (s *FTAggregateWithCursorClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTAggregateWithCursorClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTAggregateWithCursorClass) GetConstruct() data.Method { return nil }

func (s *FTAggregateWithCursorClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Count":
		return node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(s.source.Count)), true
	case "MaxIdle":
		return node.NewProperty(nil, "MaxIdle", "public", true, data.NewAnyValue(s.source.MaxIdle)), true
	}
	return nil, false
}

func (s *FTAggregateWithCursorClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Count":   node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(nil)),
		"MaxIdle": node.NewProperty(nil, "MaxIdle", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTAggregateWithCursorClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Count":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Count = val
		return nil
	case "MaxIdle":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MaxIdle = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
