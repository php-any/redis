package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTAggregateOptionsClass() data.ClassStmt {
	return &FTAggregateOptionsClass{
		source: nil,
	}
}

func NewFTAggregateOptionsClassFrom(source *v9src.FTAggregateOptions) data.ClassStmt {
	return &FTAggregateOptionsClass{
		source: source,
	}
}

type FTAggregateOptionsClass struct {
	node.Node
	source *v9src.FTAggregateOptions
}

func (s *FTAggregateOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTAggregateOptionsClassFrom(&v9src.FTAggregateOptions{}), ctx.CreateBaseContext()), nil
}

func (s *FTAggregateOptionsClass) GetName() string         { return "redis\\FTAggregateOptions" }
func (s *FTAggregateOptionsClass) GetExtend() *string      { return nil }
func (s *FTAggregateOptionsClass) GetImplements() []string { return nil }
func (s *FTAggregateOptionsClass) AsString() string        { return "FTAggregateOptions{}" }
func (s *FTAggregateOptionsClass) GetSource() any          { return s.source }
func (s *FTAggregateOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTAggregateOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTAggregateOptionsClass) GetConstruct() data.Method { return nil }

func (s *FTAggregateOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Verbatim":
		return node.NewProperty(nil, "Verbatim", "public", true, data.NewAnyValue(s.source.Verbatim)), true
	case "LoadAll":
		return node.NewProperty(nil, "LoadAll", "public", true, data.NewAnyValue(s.source.LoadAll)), true
	case "Load":
		return node.NewProperty(nil, "Load", "public", true, data.NewAnyValue(s.source.Load)), true
	case "Timeout":
		return node.NewProperty(nil, "Timeout", "public", true, data.NewAnyValue(s.source.Timeout)), true
	case "GroupBy":
		return node.NewProperty(nil, "GroupBy", "public", true, data.NewAnyValue(s.source.GroupBy)), true
	case "SortBy":
		return node.NewProperty(nil, "SortBy", "public", true, data.NewAnyValue(s.source.SortBy)), true
	case "SortByMax":
		return node.NewProperty(nil, "SortByMax", "public", true, data.NewAnyValue(s.source.SortByMax)), true
	case "Scorer":
		return node.NewProperty(nil, "Scorer", "public", true, data.NewAnyValue(s.source.Scorer)), true
	case "AddScores":
		return node.NewProperty(nil, "AddScores", "public", true, data.NewAnyValue(s.source.AddScores)), true
	case "Apply":
		return node.NewProperty(nil, "Apply", "public", true, data.NewAnyValue(s.source.Apply)), true
	case "LimitOffset":
		return node.NewProperty(nil, "LimitOffset", "public", true, data.NewAnyValue(s.source.LimitOffset)), true
	case "Limit":
		return node.NewProperty(nil, "Limit", "public", true, data.NewAnyValue(s.source.Limit)), true
	case "Filter":
		return node.NewProperty(nil, "Filter", "public", true, data.NewAnyValue(s.source.Filter)), true
	case "WithCursor":
		return node.NewProperty(nil, "WithCursor", "public", true, data.NewAnyValue(s.source.WithCursor)), true
	case "WithCursorOptions":
		return node.NewProperty(nil, "WithCursorOptions", "public", true, data.NewAnyValue(s.source.WithCursorOptions)), true
	case "Params":
		return node.NewProperty(nil, "Params", "public", true, data.NewAnyValue(s.source.Params)), true
	case "DialectVersion":
		return node.NewProperty(nil, "DialectVersion", "public", true, data.NewAnyValue(s.source.DialectVersion)), true
	}
	return nil, false
}

func (s *FTAggregateOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Verbatim":          node.NewProperty(nil, "Verbatim", "public", true, data.NewAnyValue(nil)),
		"LoadAll":           node.NewProperty(nil, "LoadAll", "public", true, data.NewAnyValue(nil)),
		"Load":              node.NewProperty(nil, "Load", "public", true, data.NewAnyValue(nil)),
		"Timeout":           node.NewProperty(nil, "Timeout", "public", true, data.NewAnyValue(nil)),
		"GroupBy":           node.NewProperty(nil, "GroupBy", "public", true, data.NewAnyValue(nil)),
		"SortBy":            node.NewProperty(nil, "SortBy", "public", true, data.NewAnyValue(nil)),
		"SortByMax":         node.NewProperty(nil, "SortByMax", "public", true, data.NewAnyValue(nil)),
		"Scorer":            node.NewProperty(nil, "Scorer", "public", true, data.NewAnyValue(nil)),
		"AddScores":         node.NewProperty(nil, "AddScores", "public", true, data.NewAnyValue(nil)),
		"Apply":             node.NewProperty(nil, "Apply", "public", true, data.NewAnyValue(nil)),
		"LimitOffset":       node.NewProperty(nil, "LimitOffset", "public", true, data.NewAnyValue(nil)),
		"Limit":             node.NewProperty(nil, "Limit", "public", true, data.NewAnyValue(nil)),
		"Filter":            node.NewProperty(nil, "Filter", "public", true, data.NewAnyValue(nil)),
		"WithCursor":        node.NewProperty(nil, "WithCursor", "public", true, data.NewAnyValue(nil)),
		"WithCursorOptions": node.NewProperty(nil, "WithCursorOptions", "public", true, data.NewAnyValue(nil)),
		"Params":            node.NewProperty(nil, "Params", "public", true, data.NewAnyValue(nil)),
		"DialectVersion":    node.NewProperty(nil, "DialectVersion", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTAggregateOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Verbatim":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Verbatim = val
		return nil
	case "LoadAll":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.LoadAll = val
		return nil
	case "Load":
		val, err := utils.Convert[[]v9src.FTAggregateLoad](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Load = val
		return nil
	case "Timeout":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Timeout = val
		return nil
	case "GroupBy":
		val, err := utils.Convert[[]v9src.FTAggregateGroupBy](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.GroupBy = val
		return nil
	case "SortBy":
		val, err := utils.Convert[[]v9src.FTAggregateSortBy](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.SortBy = val
		return nil
	case "SortByMax":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.SortByMax = val
		return nil
	case "Scorer":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Scorer = val
		return nil
	case "AddScores":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.AddScores = val
		return nil
	case "Apply":
		val, err := utils.Convert[[]v9src.FTAggregateApply](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Apply = val
		return nil
	case "LimitOffset":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.LimitOffset = val
		return nil
	case "Limit":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Limit = val
		return nil
	case "Filter":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Filter = val
		return nil
	case "WithCursor":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WithCursor = val
		return nil
	case "WithCursorOptions":
		val, err := utils.Convert[v9src.FTAggregateWithCursor](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		converted := new(v9src.FTAggregateWithCursor)
		*converted = val
		s.source.WithCursorOptions = converted
		return nil
	case "Params":
		val, err := utils.Convert[map[string]interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Params = val
		return nil
	case "DialectVersion":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.DialectVersion = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
