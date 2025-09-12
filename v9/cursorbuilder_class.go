package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewCursorBuilderClass() data.ClassStmt {
	return &CursorBuilderClass{
		source: nil,
		del:    &CursorBuilderDelMethod{source: nil},
		read:   &CursorBuilderReadMethod{source: nil},
		run:    &CursorBuilderRunMethod{source: nil},
		action: &CursorBuilderActionMethod{source: nil},
		count:  &CursorBuilderCountMethod{source: nil},
	}
}

func NewCursorBuilderClassFrom(source *v9src.CursorBuilder) data.ClassStmt {
	return &CursorBuilderClass{
		source: source,
		read:   &CursorBuilderReadMethod{source: source},
		run:    &CursorBuilderRunMethod{source: source},
		action: &CursorBuilderActionMethod{source: source},
		count:  &CursorBuilderCountMethod{source: source},
		del:    &CursorBuilderDelMethod{source: source},
	}
}

type CursorBuilderClass struct {
	node.Node
	source *v9src.CursorBuilder
	action data.Method
	count  data.Method
	del    data.Method
	read   data.Method
	run    data.Method
}

func (s *CursorBuilderClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewCursorBuilderClassFrom(&v9src.CursorBuilder{}), ctx.CreateBaseContext()), nil
}

func (s *CursorBuilderClass) GetName() string         { return "redis\\CursorBuilder" }
func (s *CursorBuilderClass) GetExtend() *string      { return nil }
func (s *CursorBuilderClass) GetImplements() []string { return nil }
func (s *CursorBuilderClass) AsString() string        { return "CursorBuilder{}" }
func (s *CursorBuilderClass) GetSource() any          { return s.source }
func (s *CursorBuilderClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "count":
		return s.count, true
	case "del":
		return s.del, true
	case "read":
		return s.read, true
	case "run":
		return s.run, true
	case "action":
		return s.action, true
	}
	return nil, false
}

func (s *CursorBuilderClass) GetMethods() []data.Method {
	return []data.Method{
		s.count,
		s.del,
		s.read,
		s.run,
		s.action,
	}
}

func (s *CursorBuilderClass) GetConstruct() data.Method { return nil }

func (s *CursorBuilderClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *CursorBuilderClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *CursorBuilderClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
