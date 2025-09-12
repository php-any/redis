package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTSearchResultClass() data.ClassStmt {
	return &FTSearchResultClass{
		source: nil,
	}
}

func NewFTSearchResultClassFrom(source *v9src.FTSearchResult) data.ClassStmt {
	return &FTSearchResultClass{
		source: source,
	}
}

type FTSearchResultClass struct {
	node.Node
	source *v9src.FTSearchResult
}

func (s *FTSearchResultClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTSearchResultClassFrom(&v9src.FTSearchResult{}), ctx.CreateBaseContext()), nil
}

func (s *FTSearchResultClass) GetName() string         { return "redis\\FTSearchResult" }
func (s *FTSearchResultClass) GetExtend() *string      { return nil }
func (s *FTSearchResultClass) GetImplements() []string { return nil }
func (s *FTSearchResultClass) AsString() string        { return "FTSearchResult{}" }
func (s *FTSearchResultClass) GetSource() any          { return s.source }
func (s *FTSearchResultClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTSearchResultClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTSearchResultClass) GetConstruct() data.Method { return nil }

func (s *FTSearchResultClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Total":
		return node.NewProperty(nil, "Total", "public", true, data.NewAnyValue(s.source.Total)), true
	case "Docs":
		return node.NewProperty(nil, "Docs", "public", true, data.NewAnyValue(s.source.Docs)), true
	}
	return nil, false
}

func (s *FTSearchResultClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Total": node.NewProperty(nil, "Total", "public", true, data.NewAnyValue(nil)),
		"Docs":  node.NewProperty(nil, "Docs", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTSearchResultClass) SetProperty(name string, value data.Value) data.Control {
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
	case "Docs":
		val, err := utils.Convert[[]v9src.Document](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Docs = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
