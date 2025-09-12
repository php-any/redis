package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewExplainBuilderClass() data.ClassStmt {
	return &ExplainBuilderClass{
		source:  nil,
		dialect: &ExplainBuilderDialectMethod{source: nil},
		run:     &ExplainBuilderRunMethod{source: nil},
	}
}

func NewExplainBuilderClassFrom(source *v9src.ExplainBuilder) data.ClassStmt {
	return &ExplainBuilderClass{
		source:  source,
		dialect: &ExplainBuilderDialectMethod{source: source},
		run:     &ExplainBuilderRunMethod{source: source},
	}
}

type ExplainBuilderClass struct {
	node.Node
	source  *v9src.ExplainBuilder
	dialect data.Method
	run     data.Method
}

func (s *ExplainBuilderClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewExplainBuilderClassFrom(&v9src.ExplainBuilder{}), ctx.CreateBaseContext()), nil
}

func (s *ExplainBuilderClass) GetName() string         { return "redis\\ExplainBuilder" }
func (s *ExplainBuilderClass) GetExtend() *string      { return nil }
func (s *ExplainBuilderClass) GetImplements() []string { return nil }
func (s *ExplainBuilderClass) AsString() string        { return "ExplainBuilder{}" }
func (s *ExplainBuilderClass) GetSource() any          { return s.source }
func (s *ExplainBuilderClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "dialect":
		return s.dialect, true
	case "run":
		return s.run, true
	}
	return nil, false
}

func (s *ExplainBuilderClass) GetMethods() []data.Method {
	return []data.Method{
		s.dialect,
		s.run,
	}
}

func (s *ExplainBuilderClass) GetConstruct() data.Method { return nil }

func (s *ExplainBuilderClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *ExplainBuilderClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *ExplainBuilderClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
