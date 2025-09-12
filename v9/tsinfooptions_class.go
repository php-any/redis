package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTSInfoOptionsClass() data.ClassStmt {
	return &TSInfoOptionsClass{
		source: nil,
	}
}

func NewTSInfoOptionsClassFrom(source *v9src.TSInfoOptions) data.ClassStmt {
	return &TSInfoOptionsClass{
		source: source,
	}
}

type TSInfoOptionsClass struct {
	node.Node
	source *v9src.TSInfoOptions
}

func (s *TSInfoOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTSInfoOptionsClassFrom(&v9src.TSInfoOptions{}), ctx.CreateBaseContext()), nil
}

func (s *TSInfoOptionsClass) GetName() string         { return "redis\\TSInfoOptions" }
func (s *TSInfoOptionsClass) GetExtend() *string      { return nil }
func (s *TSInfoOptionsClass) GetImplements() []string { return nil }
func (s *TSInfoOptionsClass) AsString() string        { return "TSInfoOptions{}" }
func (s *TSInfoOptionsClass) GetSource() any          { return s.source }
func (s *TSInfoOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *TSInfoOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *TSInfoOptionsClass) GetConstruct() data.Method { return nil }

func (s *TSInfoOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Debug":
		return node.NewProperty(nil, "Debug", "public", true, data.NewAnyValue(s.source.Debug)), true
	}
	return nil, false
}

func (s *TSInfoOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Debug": node.NewProperty(nil, "Debug", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *TSInfoOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Debug":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Debug = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
