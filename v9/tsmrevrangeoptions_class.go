package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTSMRevRangeOptionsClass() data.ClassStmt {
	return &TSMRevRangeOptionsClass{
		source: nil,
	}
}

func NewTSMRevRangeOptionsClassFrom(source *v9src.TSMRevRangeOptions) data.ClassStmt {
	return &TSMRevRangeOptionsClass{
		source: source,
	}
}

type TSMRevRangeOptionsClass struct {
	node.Node
	source *v9src.TSMRevRangeOptions
}

func (s *TSMRevRangeOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTSMRevRangeOptionsClassFrom(&v9src.TSMRevRangeOptions{}), ctx.CreateBaseContext()), nil
}

func (s *TSMRevRangeOptionsClass) GetName() string         { return "redis\\TSMRevRangeOptions" }
func (s *TSMRevRangeOptionsClass) GetExtend() *string      { return nil }
func (s *TSMRevRangeOptionsClass) GetImplements() []string { return nil }
func (s *TSMRevRangeOptionsClass) AsString() string        { return "TSMRevRangeOptions{}" }
func (s *TSMRevRangeOptionsClass) GetSource() any          { return s.source }
func (s *TSMRevRangeOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *TSMRevRangeOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *TSMRevRangeOptionsClass) GetConstruct() data.Method { return nil }

func (s *TSMRevRangeOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Latest":
		return node.NewProperty(nil, "Latest", "public", true, data.NewAnyValue(s.source.Latest)), true
	case "FilterByTS":
		return node.NewProperty(nil, "FilterByTS", "public", true, data.NewAnyValue(s.source.FilterByTS)), true
	case "FilterByValue":
		return node.NewProperty(nil, "FilterByValue", "public", true, data.NewAnyValue(s.source.FilterByValue)), true
	case "WithLabels":
		return node.NewProperty(nil, "WithLabels", "public", true, data.NewAnyValue(s.source.WithLabels)), true
	case "SelectedLabels":
		return node.NewProperty(nil, "SelectedLabels", "public", true, data.NewAnyValue(s.source.SelectedLabels)), true
	case "Count":
		return node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(s.source.Count)), true
	case "Align":
		return node.NewProperty(nil, "Align", "public", true, data.NewAnyValue(s.source.Align)), true
	case "Aggregator":
		return node.NewProperty(nil, "Aggregator", "public", true, data.NewAnyValue(s.source.Aggregator)), true
	case "BucketDuration":
		return node.NewProperty(nil, "BucketDuration", "public", true, data.NewAnyValue(s.source.BucketDuration)), true
	case "BucketTimestamp":
		return node.NewProperty(nil, "BucketTimestamp", "public", true, data.NewAnyValue(s.source.BucketTimestamp)), true
	case "Empty":
		return node.NewProperty(nil, "Empty", "public", true, data.NewAnyValue(s.source.Empty)), true
	case "GroupByLabel":
		return node.NewProperty(nil, "GroupByLabel", "public", true, data.NewAnyValue(s.source.GroupByLabel)), true
	case "Reducer":
		return node.NewProperty(nil, "Reducer", "public", true, data.NewAnyValue(s.source.Reducer)), true
	}
	return nil, false
}

func (s *TSMRevRangeOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Latest":          node.NewProperty(nil, "Latest", "public", true, data.NewAnyValue(nil)),
		"FilterByTS":      node.NewProperty(nil, "FilterByTS", "public", true, data.NewAnyValue(nil)),
		"FilterByValue":   node.NewProperty(nil, "FilterByValue", "public", true, data.NewAnyValue(nil)),
		"WithLabels":      node.NewProperty(nil, "WithLabels", "public", true, data.NewAnyValue(nil)),
		"SelectedLabels":  node.NewProperty(nil, "SelectedLabels", "public", true, data.NewAnyValue(nil)),
		"Count":           node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(nil)),
		"Align":           node.NewProperty(nil, "Align", "public", true, data.NewAnyValue(nil)),
		"Aggregator":      node.NewProperty(nil, "Aggregator", "public", true, data.NewAnyValue(nil)),
		"BucketDuration":  node.NewProperty(nil, "BucketDuration", "public", true, data.NewAnyValue(nil)),
		"BucketTimestamp": node.NewProperty(nil, "BucketTimestamp", "public", true, data.NewAnyValue(nil)),
		"Empty":           node.NewProperty(nil, "Empty", "public", true, data.NewAnyValue(nil)),
		"GroupByLabel":    node.NewProperty(nil, "GroupByLabel", "public", true, data.NewAnyValue(nil)),
		"Reducer":         node.NewProperty(nil, "Reducer", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *TSMRevRangeOptionsClass) SetProperty(name string, value data.Value) data.Control {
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
	case "FilterByTS":
		val, err := utils.Convert[[]int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.FilterByTS = val
		return nil
	case "FilterByValue":
		val, err := utils.Convert[[]int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.FilterByValue = val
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
	case "Count":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Count = val
		return nil
	case "Align":
		val, err := utils.Convert[interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Align = val
		return nil
	case "Aggregator":
		val, err := utils.Convert[v9src.Aggregator](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Aggregator = val
		return nil
	case "BucketDuration":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.BucketDuration = val
		return nil
	case "BucketTimestamp":
		val, err := utils.Convert[interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.BucketTimestamp = val
		return nil
	case "Empty":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Empty = val
		return nil
	case "GroupByLabel":
		val, err := utils.Convert[interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.GroupByLabel = val
		return nil
	case "Reducer":
		val, err := utils.Convert[interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Reducer = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
