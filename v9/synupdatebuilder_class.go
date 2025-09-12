package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewSynUpdateBuilderClass() data.ClassStmt {
	return &SynUpdateBuilderClass{
		source:          nil,
		skipInitialScan: &SynUpdateBuilderSkipInitialScanMethod{source: nil},
		terms:           &SynUpdateBuilderTermsMethod{source: nil},
		run:             &SynUpdateBuilderRunMethod{source: nil},
	}
}

func NewSynUpdateBuilderClassFrom(source *v9src.SynUpdateBuilder) data.ClassStmt {
	return &SynUpdateBuilderClass{
		source:          source,
		run:             &SynUpdateBuilderRunMethod{source: source},
		skipInitialScan: &SynUpdateBuilderSkipInitialScanMethod{source: source},
		terms:           &SynUpdateBuilderTermsMethod{source: source},
	}
}

type SynUpdateBuilderClass struct {
	node.Node
	source          *v9src.SynUpdateBuilder
	run             data.Method
	skipInitialScan data.Method
	terms           data.Method
}

func (s *SynUpdateBuilderClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewSynUpdateBuilderClassFrom(&v9src.SynUpdateBuilder{}), ctx.CreateBaseContext()), nil
}

func (s *SynUpdateBuilderClass) GetName() string         { return "redis\\SynUpdateBuilder" }
func (s *SynUpdateBuilderClass) GetExtend() *string      { return nil }
func (s *SynUpdateBuilderClass) GetImplements() []string { return nil }
func (s *SynUpdateBuilderClass) AsString() string        { return "SynUpdateBuilder{}" }
func (s *SynUpdateBuilderClass) GetSource() any          { return s.source }
func (s *SynUpdateBuilderClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "skipInitialScan":
		return s.skipInitialScan, true
	case "terms":
		return s.terms, true
	case "run":
		return s.run, true
	}
	return nil, false
}

func (s *SynUpdateBuilderClass) GetMethods() []data.Method {
	return []data.Method{
		s.run,
		s.skipInitialScan,
		s.terms,
	}
}

func (s *SynUpdateBuilderClass) GetConstruct() data.Method { return nil }

func (s *SynUpdateBuilderClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *SynUpdateBuilderClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *SynUpdateBuilderClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
