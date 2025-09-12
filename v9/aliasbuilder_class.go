package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewAliasBuilderClass() data.ClassStmt {
	return &AliasBuilderClass{
		source: nil,
		update: &AliasBuilderUpdateMethod{source: nil},
		action: &AliasBuilderActionMethod{source: nil},
		add:    &AliasBuilderAddMethod{source: nil},
		del:    &AliasBuilderDelMethod{source: nil},
		run:    &AliasBuilderRunMethod{source: nil},
	}
}

func NewAliasBuilderClassFrom(source *v9src.AliasBuilder) data.ClassStmt {
	return &AliasBuilderClass{
		source: source,
		add:    &AliasBuilderAddMethod{source: source},
		del:    &AliasBuilderDelMethod{source: source},
		run:    &AliasBuilderRunMethod{source: source},
		update: &AliasBuilderUpdateMethod{source: source},
		action: &AliasBuilderActionMethod{source: source},
	}
}

type AliasBuilderClass struct {
	node.Node
	source *v9src.AliasBuilder
	action data.Method
	add    data.Method
	del    data.Method
	run    data.Method
	update data.Method
}

func (s *AliasBuilderClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewAliasBuilderClassFrom(&v9src.AliasBuilder{}), ctx.CreateBaseContext()), nil
}

func (s *AliasBuilderClass) GetName() string         { return "redis\\AliasBuilder" }
func (s *AliasBuilderClass) GetExtend() *string      { return nil }
func (s *AliasBuilderClass) GetImplements() []string { return nil }
func (s *AliasBuilderClass) AsString() string        { return "AliasBuilder{}" }
func (s *AliasBuilderClass) GetSource() any          { return s.source }
func (s *AliasBuilderClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "action":
		return s.action, true
	case "add":
		return s.add, true
	case "del":
		return s.del, true
	case "run":
		return s.run, true
	case "update":
		return s.update, true
	}
	return nil, false
}

func (s *AliasBuilderClass) GetMethods() []data.Method {
	return []data.Method{
		s.add,
		s.del,
		s.run,
		s.update,
		s.action,
	}
}

func (s *AliasBuilderClass) GetConstruct() data.Method { return nil }

func (s *AliasBuilderClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *AliasBuilderClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *AliasBuilderClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
