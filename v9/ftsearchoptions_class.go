package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTSearchOptionsClass() data.ClassStmt {
	return &FTSearchOptionsClass{
		source: nil,
	}
}

func NewFTSearchOptionsClassFrom(source *v9src.FTSearchOptions) data.ClassStmt {
	return &FTSearchOptionsClass{
		source: source,
	}
}

type FTSearchOptionsClass struct {
	node.Node
	source *v9src.FTSearchOptions
}

func (s *FTSearchOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTSearchOptionsClassFrom(&v9src.FTSearchOptions{}), ctx.CreateBaseContext()), nil
}

func (s *FTSearchOptionsClass) GetName() string         { return "redis\\FTSearchOptions" }
func (s *FTSearchOptionsClass) GetExtend() *string      { return nil }
func (s *FTSearchOptionsClass) GetImplements() []string { return nil }
func (s *FTSearchOptionsClass) AsString() string        { return "FTSearchOptions{}" }
func (s *FTSearchOptionsClass) GetSource() any          { return s.source }
func (s *FTSearchOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTSearchOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTSearchOptionsClass) GetConstruct() data.Method { return nil }

func (s *FTSearchOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "NoContent":
		return node.NewProperty(nil, "NoContent", "public", true, data.NewAnyValue(s.source.NoContent)), true
	case "Verbatim":
		return node.NewProperty(nil, "Verbatim", "public", true, data.NewAnyValue(s.source.Verbatim)), true
	case "NoStopWords":
		return node.NewProperty(nil, "NoStopWords", "public", true, data.NewAnyValue(s.source.NoStopWords)), true
	case "WithScores":
		return node.NewProperty(nil, "WithScores", "public", true, data.NewAnyValue(s.source.WithScores)), true
	case "WithPayloads":
		return node.NewProperty(nil, "WithPayloads", "public", true, data.NewAnyValue(s.source.WithPayloads)), true
	case "WithSortKeys":
		return node.NewProperty(nil, "WithSortKeys", "public", true, data.NewAnyValue(s.source.WithSortKeys)), true
	case "Filters":
		return node.NewProperty(nil, "Filters", "public", true, data.NewAnyValue(s.source.Filters)), true
	case "GeoFilter":
		return node.NewProperty(nil, "GeoFilter", "public", true, data.NewAnyValue(s.source.GeoFilter)), true
	case "InKeys":
		return node.NewProperty(nil, "InKeys", "public", true, data.NewAnyValue(s.source.InKeys)), true
	case "InFields":
		return node.NewProperty(nil, "InFields", "public", true, data.NewAnyValue(s.source.InFields)), true
	case "Return":
		return node.NewProperty(nil, "Return", "public", true, data.NewAnyValue(s.source.Return)), true
	case "Slop":
		return node.NewProperty(nil, "Slop", "public", true, data.NewAnyValue(s.source.Slop)), true
	case "Timeout":
		return node.NewProperty(nil, "Timeout", "public", true, data.NewAnyValue(s.source.Timeout)), true
	case "InOrder":
		return node.NewProperty(nil, "InOrder", "public", true, data.NewAnyValue(s.source.InOrder)), true
	case "Language":
		return node.NewProperty(nil, "Language", "public", true, data.NewAnyValue(s.source.Language)), true
	case "Expander":
		return node.NewProperty(nil, "Expander", "public", true, data.NewAnyValue(s.source.Expander)), true
	case "Scorer":
		return node.NewProperty(nil, "Scorer", "public", true, data.NewAnyValue(s.source.Scorer)), true
	case "ExplainScore":
		return node.NewProperty(nil, "ExplainScore", "public", true, data.NewAnyValue(s.source.ExplainScore)), true
	case "Payload":
		return node.NewProperty(nil, "Payload", "public", true, data.NewAnyValue(s.source.Payload)), true
	case "SortBy":
		return node.NewProperty(nil, "SortBy", "public", true, data.NewAnyValue(s.source.SortBy)), true
	case "SortByWithCount":
		return node.NewProperty(nil, "SortByWithCount", "public", true, data.NewAnyValue(s.source.SortByWithCount)), true
	case "LimitOffset":
		return node.NewProperty(nil, "LimitOffset", "public", true, data.NewAnyValue(s.source.LimitOffset)), true
	case "Limit":
		return node.NewProperty(nil, "Limit", "public", true, data.NewAnyValue(s.source.Limit)), true
	case "CountOnly":
		return node.NewProperty(nil, "CountOnly", "public", true, data.NewAnyValue(s.source.CountOnly)), true
	case "Params":
		return node.NewProperty(nil, "Params", "public", true, data.NewAnyValue(s.source.Params)), true
	case "DialectVersion":
		return node.NewProperty(nil, "DialectVersion", "public", true, data.NewAnyValue(s.source.DialectVersion)), true
	}
	return nil, false
}

func (s *FTSearchOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"NoContent":       node.NewProperty(nil, "NoContent", "public", true, data.NewAnyValue(nil)),
		"Verbatim":        node.NewProperty(nil, "Verbatim", "public", true, data.NewAnyValue(nil)),
		"NoStopWords":     node.NewProperty(nil, "NoStopWords", "public", true, data.NewAnyValue(nil)),
		"WithScores":      node.NewProperty(nil, "WithScores", "public", true, data.NewAnyValue(nil)),
		"WithPayloads":    node.NewProperty(nil, "WithPayloads", "public", true, data.NewAnyValue(nil)),
		"WithSortKeys":    node.NewProperty(nil, "WithSortKeys", "public", true, data.NewAnyValue(nil)),
		"Filters":         node.NewProperty(nil, "Filters", "public", true, data.NewAnyValue(nil)),
		"GeoFilter":       node.NewProperty(nil, "GeoFilter", "public", true, data.NewAnyValue(nil)),
		"InKeys":          node.NewProperty(nil, "InKeys", "public", true, data.NewAnyValue(nil)),
		"InFields":        node.NewProperty(nil, "InFields", "public", true, data.NewAnyValue(nil)),
		"Return":          node.NewProperty(nil, "Return", "public", true, data.NewAnyValue(nil)),
		"Slop":            node.NewProperty(nil, "Slop", "public", true, data.NewAnyValue(nil)),
		"Timeout":         node.NewProperty(nil, "Timeout", "public", true, data.NewAnyValue(nil)),
		"InOrder":         node.NewProperty(nil, "InOrder", "public", true, data.NewAnyValue(nil)),
		"Language":        node.NewProperty(nil, "Language", "public", true, data.NewAnyValue(nil)),
		"Expander":        node.NewProperty(nil, "Expander", "public", true, data.NewAnyValue(nil)),
		"Scorer":          node.NewProperty(nil, "Scorer", "public", true, data.NewAnyValue(nil)),
		"ExplainScore":    node.NewProperty(nil, "ExplainScore", "public", true, data.NewAnyValue(nil)),
		"Payload":         node.NewProperty(nil, "Payload", "public", true, data.NewAnyValue(nil)),
		"SortBy":          node.NewProperty(nil, "SortBy", "public", true, data.NewAnyValue(nil)),
		"SortByWithCount": node.NewProperty(nil, "SortByWithCount", "public", true, data.NewAnyValue(nil)),
		"LimitOffset":     node.NewProperty(nil, "LimitOffset", "public", true, data.NewAnyValue(nil)),
		"Limit":           node.NewProperty(nil, "Limit", "public", true, data.NewAnyValue(nil)),
		"CountOnly":       node.NewProperty(nil, "CountOnly", "public", true, data.NewAnyValue(nil)),
		"Params":          node.NewProperty(nil, "Params", "public", true, data.NewAnyValue(nil)),
		"DialectVersion":  node.NewProperty(nil, "DialectVersion", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTSearchOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "NoContent":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NoContent = val
		return nil
	case "Verbatim":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Verbatim = val
		return nil
	case "NoStopWords":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NoStopWords = val
		return nil
	case "WithScores":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WithScores = val
		return nil
	case "WithPayloads":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WithPayloads = val
		return nil
	case "WithSortKeys":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WithSortKeys = val
		return nil
	case "Filters":
		val, err := utils.Convert[[]v9src.FTSearchFilter](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Filters = val
		return nil
	case "GeoFilter":
		val, err := utils.Convert[[]v9src.FTSearchGeoFilter](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.GeoFilter = val
		return nil
	case "InKeys":
		val, err := utils.Convert[[]interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.InKeys = val
		return nil
	case "InFields":
		val, err := utils.Convert[[]interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.InFields = val
		return nil
	case "Return":
		val, err := utils.Convert[[]v9src.FTSearchReturn](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Return = val
		return nil
	case "Slop":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Slop = val
		return nil
	case "Timeout":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Timeout = val
		return nil
	case "InOrder":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.InOrder = val
		return nil
	case "Language":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Language = val
		return nil
	case "Expander":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Expander = val
		return nil
	case "Scorer":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Scorer = val
		return nil
	case "ExplainScore":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ExplainScore = val
		return nil
	case "Payload":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Payload = val
		return nil
	case "SortBy":
		val, err := utils.Convert[[]v9src.FTSearchSortBy](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.SortBy = val
		return nil
	case "SortByWithCount":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.SortByWithCount = val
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
	case "CountOnly":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.CountOnly = val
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
