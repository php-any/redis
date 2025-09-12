package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTSpellCheckOptionsClass() data.ClassStmt {
	return &FTSpellCheckOptionsClass{
		source: nil,
	}
}

func NewFTSpellCheckOptionsClassFrom(source *v9src.FTSpellCheckOptions) data.ClassStmt {
	return &FTSpellCheckOptionsClass{
		source: source,
	}
}

type FTSpellCheckOptionsClass struct {
	node.Node
	source *v9src.FTSpellCheckOptions
}

func (s *FTSpellCheckOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTSpellCheckOptionsClassFrom(&v9src.FTSpellCheckOptions{}), ctx.CreateBaseContext()), nil
}

func (s *FTSpellCheckOptionsClass) GetName() string         { return "redis\\FTSpellCheckOptions" }
func (s *FTSpellCheckOptionsClass) GetExtend() *string      { return nil }
func (s *FTSpellCheckOptionsClass) GetImplements() []string { return nil }
func (s *FTSpellCheckOptionsClass) AsString() string        { return "FTSpellCheckOptions{}" }
func (s *FTSpellCheckOptionsClass) GetSource() any          { return s.source }
func (s *FTSpellCheckOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTSpellCheckOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTSpellCheckOptionsClass) GetConstruct() data.Method { return nil }

func (s *FTSpellCheckOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Distance":
		return node.NewProperty(nil, "Distance", "public", true, data.NewAnyValue(s.source.Distance)), true
	case "Terms":
		return node.NewProperty(nil, "Terms", "public", true, data.NewAnyValue(s.source.Terms)), true
	case "Dialect":
		return node.NewProperty(nil, "Dialect", "public", true, data.NewAnyValue(s.source.Dialect)), true
	}
	return nil, false
}

func (s *FTSpellCheckOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Distance": node.NewProperty(nil, "Distance", "public", true, data.NewAnyValue(nil)),
		"Terms":    node.NewProperty(nil, "Terms", "public", true, data.NewAnyValue(nil)),
		"Dialect":  node.NewProperty(nil, "Dialect", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTSpellCheckOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Distance":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Distance = val
		return nil
	case "Terms":
		val, err := utils.Convert[v9src.FTSpellCheckTerms](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		converted := new(v9src.FTSpellCheckTerms)
		*converted = val
		s.source.Terms = converted
		return nil
	case "Dialect":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Dialect = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
