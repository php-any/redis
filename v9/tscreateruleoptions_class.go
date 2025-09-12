package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTSCreateRuleOptionsClass() data.ClassStmt {
	return &TSCreateRuleOptionsClass{
		source: nil,
	}
}

func NewTSCreateRuleOptionsClassFrom(source *v9src.TSCreateRuleOptions) data.ClassStmt {
	return &TSCreateRuleOptionsClass{
		source: source,
	}
}

type TSCreateRuleOptionsClass struct {
	node.Node
	source *v9src.TSCreateRuleOptions
}

func (s *TSCreateRuleOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTSCreateRuleOptionsClassFrom(&v9src.TSCreateRuleOptions{}), ctx.CreateBaseContext()), nil
}

func (s *TSCreateRuleOptionsClass) GetName() string         { return "redis\\TSCreateRuleOptions" }
func (s *TSCreateRuleOptionsClass) GetExtend() *string      { return nil }
func (s *TSCreateRuleOptionsClass) GetImplements() []string { return nil }
func (s *TSCreateRuleOptionsClass) AsString() string        { return "TSCreateRuleOptions{}" }
func (s *TSCreateRuleOptionsClass) GetSource() any          { return s.source }
func (s *TSCreateRuleOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *TSCreateRuleOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *TSCreateRuleOptionsClass) GetConstruct() data.Method { return nil }

func (s *TSCreateRuleOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *TSCreateRuleOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *TSCreateRuleOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
