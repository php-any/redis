package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewSpellCheckBuilderClass() data.ClassStmt {
	return &SpellCheckBuilderClass{
		source:   nil,
		dialect:  &SpellCheckBuilderDialectMethod{source: nil},
		distance: &SpellCheckBuilderDistanceMethod{source: nil},
		run:      &SpellCheckBuilderRunMethod{source: nil},
		terms:    &SpellCheckBuilderTermsMethod{source: nil},
	}
}

func NewSpellCheckBuilderClassFrom(source *v9src.SpellCheckBuilder) data.ClassStmt {
	return &SpellCheckBuilderClass{
		source:   source,
		dialect:  &SpellCheckBuilderDialectMethod{source: source},
		distance: &SpellCheckBuilderDistanceMethod{source: source},
		run:      &SpellCheckBuilderRunMethod{source: source},
		terms:    &SpellCheckBuilderTermsMethod{source: source},
	}
}

type SpellCheckBuilderClass struct {
	node.Node
	source   *v9src.SpellCheckBuilder
	distance data.Method
	run      data.Method
	terms    data.Method
	dialect  data.Method
}

func (s *SpellCheckBuilderClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewSpellCheckBuilderClassFrom(&v9src.SpellCheckBuilder{}), ctx.CreateBaseContext()), nil
}

func (s *SpellCheckBuilderClass) GetName() string         { return "redis\\SpellCheckBuilder" }
func (s *SpellCheckBuilderClass) GetExtend() *string      { return nil }
func (s *SpellCheckBuilderClass) GetImplements() []string { return nil }
func (s *SpellCheckBuilderClass) AsString() string        { return "SpellCheckBuilder{}" }
func (s *SpellCheckBuilderClass) GetSource() any          { return s.source }
func (s *SpellCheckBuilderClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "dialect":
		return s.dialect, true
	case "distance":
		return s.distance, true
	case "run":
		return s.run, true
	case "terms":
		return s.terms, true
	}
	return nil, false
}

func (s *SpellCheckBuilderClass) GetMethods() []data.Method {
	return []data.Method{
		s.dialect,
		s.distance,
		s.run,
		s.terms,
	}
}

func (s *SpellCheckBuilderClass) GetConstruct() data.Method { return nil }

func (s *SpellCheckBuilderClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *SpellCheckBuilderClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *SpellCheckBuilderClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
