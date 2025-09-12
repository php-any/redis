package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTExplainOptionsClass() data.ClassStmt {
	return &FTExplainOptionsClass{
		source: nil,
	}
}

func NewFTExplainOptionsClassFrom(source *v9src.FTExplainOptions) data.ClassStmt {
	return &FTExplainOptionsClass{
		source: source,
	}
}

type FTExplainOptionsClass struct {
	node.Node
	source *v9src.FTExplainOptions
}

func (s *FTExplainOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTExplainOptionsClassFrom(&v9src.FTExplainOptions{}), ctx.CreateBaseContext()), nil
}

func (s *FTExplainOptionsClass) GetName() string         { return "redis\\FTExplainOptions" }
func (s *FTExplainOptionsClass) GetExtend() *string      { return nil }
func (s *FTExplainOptionsClass) GetImplements() []string { return nil }
func (s *FTExplainOptionsClass) AsString() string        { return "FTExplainOptions{}" }
func (s *FTExplainOptionsClass) GetSource() any          { return s.source }
func (s *FTExplainOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTExplainOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTExplainOptionsClass) GetConstruct() data.Method { return nil }

func (s *FTExplainOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Dialect":
		return node.NewProperty(nil, "Dialect", "public", true, data.NewAnyValue(s.source.Dialect)), true
	}
	return nil, false
}

func (s *FTExplainOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Dialect": node.NewProperty(nil, "Dialect", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTExplainOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Dialect":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Dialect = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
