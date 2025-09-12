package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTAggregateResultClass() data.ClassStmt {
	return &FTAggregateResultClass{
		source: nil,
	}
}

func NewFTAggregateResultClassFrom(source *v9src.FTAggregateResult) data.ClassStmt {
	return &FTAggregateResultClass{
		source: source,
	}
}

type FTAggregateResultClass struct {
	node.Node
	source *v9src.FTAggregateResult
}

func (s *FTAggregateResultClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTAggregateResultClassFrom(&v9src.FTAggregateResult{}), ctx.CreateBaseContext()), nil
}

func (s *FTAggregateResultClass) GetName() string         { return "redis\\FTAggregateResult" }
func (s *FTAggregateResultClass) GetExtend() *string      { return nil }
func (s *FTAggregateResultClass) GetImplements() []string { return nil }
func (s *FTAggregateResultClass) AsString() string        { return "FTAggregateResult{}" }
func (s *FTAggregateResultClass) GetSource() any          { return s.source }
func (s *FTAggregateResultClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTAggregateResultClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTAggregateResultClass) GetConstruct() data.Method { return nil }

func (s *FTAggregateResultClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Total":
		return node.NewProperty(nil, "Total", "public", true, data.NewAnyValue(s.source.Total)), true
	case "Rows":
		return node.NewProperty(nil, "Rows", "public", true, data.NewAnyValue(s.source.Rows)), true
	}
	return nil, false
}

func (s *FTAggregateResultClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Total": node.NewProperty(nil, "Total", "public", true, data.NewAnyValue(nil)),
		"Rows":  node.NewProperty(nil, "Rows", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTAggregateResultClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Total":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Total = val
		return nil
	case "Rows":
		val, err := utils.Convert[[]v9src.AggregateRow](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Rows = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
