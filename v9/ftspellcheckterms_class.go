package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTSpellCheckTermsClass() data.ClassStmt {
	return &FTSpellCheckTermsClass{
		source: nil,
	}
}

func NewFTSpellCheckTermsClassFrom(source *v9src.FTSpellCheckTerms) data.ClassStmt {
	return &FTSpellCheckTermsClass{
		source: source,
	}
}

type FTSpellCheckTermsClass struct {
	node.Node
	source *v9src.FTSpellCheckTerms
}

func (s *FTSpellCheckTermsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTSpellCheckTermsClassFrom(&v9src.FTSpellCheckTerms{}), ctx.CreateBaseContext()), nil
}

func (s *FTSpellCheckTermsClass) GetName() string         { return "redis\\FTSpellCheckTerms" }
func (s *FTSpellCheckTermsClass) GetExtend() *string      { return nil }
func (s *FTSpellCheckTermsClass) GetImplements() []string { return nil }
func (s *FTSpellCheckTermsClass) AsString() string        { return "FTSpellCheckTerms{}" }
func (s *FTSpellCheckTermsClass) GetSource() any          { return s.source }
func (s *FTSpellCheckTermsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTSpellCheckTermsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTSpellCheckTermsClass) GetConstruct() data.Method { return nil }

func (s *FTSpellCheckTermsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Inclusion":
		return node.NewProperty(nil, "Inclusion", "public", true, data.NewAnyValue(s.source.Inclusion)), true
	case "Dictionary":
		return node.NewProperty(nil, "Dictionary", "public", true, data.NewAnyValue(s.source.Dictionary)), true
	case "Terms":
		return node.NewProperty(nil, "Terms", "public", true, data.NewAnyValue(s.source.Terms)), true
	}
	return nil, false
}

func (s *FTSpellCheckTermsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Inclusion":  node.NewProperty(nil, "Inclusion", "public", true, data.NewAnyValue(nil)),
		"Dictionary": node.NewProperty(nil, "Dictionary", "public", true, data.NewAnyValue(nil)),
		"Terms":      node.NewProperty(nil, "Terms", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTSpellCheckTermsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Inclusion":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Inclusion = val
		return nil
	case "Dictionary":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Dictionary = val
		return nil
	case "Terms":
		val, err := utils.Convert[[]interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Terms = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
