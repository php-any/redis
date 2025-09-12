package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTagValsBuilderClass() data.ClassStmt {
	return &TagValsBuilderClass{
		source: nil,
		run:    &TagValsBuilderRunMethod{source: nil},
	}
}

func NewTagValsBuilderClassFrom(source *v9src.TagValsBuilder) data.ClassStmt {
	return &TagValsBuilderClass{
		source: source,
		run:    &TagValsBuilderRunMethod{source: source},
	}
}

type TagValsBuilderClass struct {
	node.Node
	source *v9src.TagValsBuilder
	run    data.Method
}

func (s *TagValsBuilderClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTagValsBuilderClassFrom(&v9src.TagValsBuilder{}), ctx.CreateBaseContext()), nil
}

func (s *TagValsBuilderClass) GetName() string         { return "redis\\TagValsBuilder" }
func (s *TagValsBuilderClass) GetExtend() *string      { return nil }
func (s *TagValsBuilderClass) GetImplements() []string { return nil }
func (s *TagValsBuilderClass) AsString() string        { return "TagValsBuilder{}" }
func (s *TagValsBuilderClass) GetSource() any          { return s.source }
func (s *TagValsBuilderClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "run":
		return s.run, true
	}
	return nil, false
}

func (s *TagValsBuilderClass) GetMethods() []data.Method {
	return []data.Method{
		s.run,
	}
}

func (s *TagValsBuilderClass) GetConstruct() data.Method { return nil }

func (s *TagValsBuilderClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *TagValsBuilderClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *TagValsBuilderClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
