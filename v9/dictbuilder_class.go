package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewDictBuilderClass() data.ClassStmt {
	return &DictBuilderClass{
		source: nil,
		action: &DictBuilderActionMethod{source: nil},
		add:    &DictBuilderAddMethod{source: nil},
		del:    &DictBuilderDelMethod{source: nil},
		dump:   &DictBuilderDumpMethod{source: nil},
		run:    &DictBuilderRunMethod{source: nil},
	}
}

func NewDictBuilderClassFrom(source *v9src.DictBuilder) data.ClassStmt {
	return &DictBuilderClass{
		source: source,
		del:    &DictBuilderDelMethod{source: source},
		dump:   &DictBuilderDumpMethod{source: source},
		run:    &DictBuilderRunMethod{source: source},
		action: &DictBuilderActionMethod{source: source},
		add:    &DictBuilderAddMethod{source: source},
	}
}

type DictBuilderClass struct {
	node.Node
	source *v9src.DictBuilder
	dump   data.Method
	run    data.Method
	action data.Method
	add    data.Method
	del    data.Method
}

func (s *DictBuilderClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewDictBuilderClassFrom(&v9src.DictBuilder{}), ctx.CreateBaseContext()), nil
}

func (s *DictBuilderClass) GetName() string         { return "redis\\DictBuilder" }
func (s *DictBuilderClass) GetExtend() *string      { return nil }
func (s *DictBuilderClass) GetImplements() []string { return nil }
func (s *DictBuilderClass) AsString() string        { return "DictBuilder{}" }
func (s *DictBuilderClass) GetSource() any          { return s.source }
func (s *DictBuilderClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "action":
		return s.action, true
	case "add":
		return s.add, true
	case "del":
		return s.del, true
	case "dump":
		return s.dump, true
	case "run":
		return s.run, true
	}
	return nil, false
}

func (s *DictBuilderClass) GetMethods() []data.Method {
	return []data.Method{
		s.action,
		s.add,
		s.del,
		s.dump,
		s.run,
	}
}

func (s *DictBuilderClass) GetConstruct() data.Method { return nil }

func (s *DictBuilderClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *DictBuilderClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *DictBuilderClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
