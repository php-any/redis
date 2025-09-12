package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewDropIndexBuilderClass() data.ClassStmt {
	return &DropIndexBuilderClass{
		source:     nil,
		deleteDocs: &DropIndexBuilderDeleteDocsMethod{source: nil},
		run:        &DropIndexBuilderRunMethod{source: nil},
	}
}

func NewDropIndexBuilderClassFrom(source *v9src.DropIndexBuilder) data.ClassStmt {
	return &DropIndexBuilderClass{
		source:     source,
		deleteDocs: &DropIndexBuilderDeleteDocsMethod{source: source},
		run:        &DropIndexBuilderRunMethod{source: source},
	}
}

type DropIndexBuilderClass struct {
	node.Node
	source     *v9src.DropIndexBuilder
	deleteDocs data.Method
	run        data.Method
}

func (s *DropIndexBuilderClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewDropIndexBuilderClassFrom(&v9src.DropIndexBuilder{}), ctx.CreateBaseContext()), nil
}

func (s *DropIndexBuilderClass) GetName() string         { return "redis\\DropIndexBuilder" }
func (s *DropIndexBuilderClass) GetExtend() *string      { return nil }
func (s *DropIndexBuilderClass) GetImplements() []string { return nil }
func (s *DropIndexBuilderClass) AsString() string        { return "DropIndexBuilder{}" }
func (s *DropIndexBuilderClass) GetSource() any          { return s.source }
func (s *DropIndexBuilderClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "deleteDocs":
		return s.deleteDocs, true
	case "run":
		return s.run, true
	}
	return nil, false
}

func (s *DropIndexBuilderClass) GetMethods() []data.Method {
	return []data.Method{
		s.deleteDocs,
		s.run,
	}
}

func (s *DropIndexBuilderClass) GetConstruct() data.Method { return nil }

func (s *DropIndexBuilderClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *DropIndexBuilderClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *DropIndexBuilderClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
