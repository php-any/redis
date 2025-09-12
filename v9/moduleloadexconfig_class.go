package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewModuleLoadexConfigClass() data.ClassStmt {
	return &ModuleLoadexConfigClass{
		source: nil,
	}
}

func NewModuleLoadexConfigClassFrom(source *v9src.ModuleLoadexConfig) data.ClassStmt {
	return &ModuleLoadexConfigClass{
		source: source,
	}
}

type ModuleLoadexConfigClass struct {
	node.Node
	source *v9src.ModuleLoadexConfig
}

func (s *ModuleLoadexConfigClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewModuleLoadexConfigClassFrom(&v9src.ModuleLoadexConfig{}), ctx.CreateBaseContext()), nil
}

func (s *ModuleLoadexConfigClass) GetName() string         { return "redis\\ModuleLoadexConfig" }
func (s *ModuleLoadexConfigClass) GetExtend() *string      { return nil }
func (s *ModuleLoadexConfigClass) GetImplements() []string { return nil }
func (s *ModuleLoadexConfigClass) AsString() string        { return "ModuleLoadexConfig{}" }
func (s *ModuleLoadexConfigClass) GetSource() any          { return s.source }
func (s *ModuleLoadexConfigClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *ModuleLoadexConfigClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *ModuleLoadexConfigClass) GetConstruct() data.Method { return nil }

func (s *ModuleLoadexConfigClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Path":
		return node.NewProperty(nil, "Path", "public", true, data.NewAnyValue(s.source.Path)), true
	case "Conf":
		return node.NewProperty(nil, "Conf", "public", true, data.NewAnyValue(s.source.Conf)), true
	case "Args":
		return node.NewProperty(nil, "Args", "public", true, data.NewAnyValue(s.source.Args)), true
	}
	return nil, false
}

func (s *ModuleLoadexConfigClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Path": node.NewProperty(nil, "Path", "public", true, data.NewAnyValue(nil)),
		"Conf": node.NewProperty(nil, "Conf", "public", true, data.NewAnyValue(nil)),
		"Args": node.NewProperty(nil, "Args", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *ModuleLoadexConfigClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Path":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Path = val
		return nil
	case "Conf":
		val, err := utils.Convert[map[string]interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Conf = val
		return nil
	case "Args":
		val, err := utils.Convert[[]interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Args = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
