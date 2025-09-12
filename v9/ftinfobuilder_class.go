package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTInfoBuilderClass() data.ClassStmt {
	return &FTInfoBuilderClass{
		source: nil,
		run:    &FTInfoBuilderRunMethod{source: nil},
	}
}

func NewFTInfoBuilderClassFrom(source *v9src.FTInfoBuilder) data.ClassStmt {
	return &FTInfoBuilderClass{
		source: source,
		run:    &FTInfoBuilderRunMethod{source: source},
	}
}

type FTInfoBuilderClass struct {
	node.Node
	source *v9src.FTInfoBuilder
	run    data.Method
}

func (s *FTInfoBuilderClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTInfoBuilderClassFrom(&v9src.FTInfoBuilder{}), ctx.CreateBaseContext()), nil
}

func (s *FTInfoBuilderClass) GetName() string         { return "redis\\FTInfoBuilder" }
func (s *FTInfoBuilderClass) GetExtend() *string      { return nil }
func (s *FTInfoBuilderClass) GetImplements() []string { return nil }
func (s *FTInfoBuilderClass) AsString() string        { return "FTInfoBuilder{}" }
func (s *FTInfoBuilderClass) GetSource() any          { return s.source }
func (s *FTInfoBuilderClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "run":
		return s.run, true
	}
	return nil, false
}

func (s *FTInfoBuilderClass) GetMethods() []data.Method {
	return []data.Method{
		s.run,
	}
}

func (s *FTInfoBuilderClass) GetConstruct() data.Method { return nil }

func (s *FTInfoBuilderClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTInfoBuilderClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *FTInfoBuilderClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
