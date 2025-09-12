package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

func NewRunningScriptClass() data.ClassStmt {
	return &RunningScriptClass{
		source: nil,
	}
}

func NewRunningScriptClassFrom(source *v9src.RunningScript) data.ClassStmt {
	return &RunningScriptClass{
		source: source,
	}
}

type RunningScriptClass struct {
	node.Node
	source *v9src.RunningScript
}

func (s *RunningScriptClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewRunningScriptClassFrom(&v9src.RunningScript{}), ctx.CreateBaseContext()), nil
}

func (s *RunningScriptClass) GetName() string         { return "redis\\RunningScript" }
func (s *RunningScriptClass) GetExtend() *string      { return nil }
func (s *RunningScriptClass) GetImplements() []string { return nil }
func (s *RunningScriptClass) AsString() string        { return "RunningScript{}" }
func (s *RunningScriptClass) GetSource() any          { return s.source }
func (s *RunningScriptClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *RunningScriptClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *RunningScriptClass) GetConstruct() data.Method { return nil }

func (s *RunningScriptClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Name":
		return node.NewProperty(nil, "Name", "public", true, data.NewAnyValue(s.source.Name)), true
	case "Command":
		return node.NewProperty(nil, "Command", "public", true, data.NewAnyValue(s.source.Command)), true
	case "Duration":
		return node.NewProperty(nil, "Duration", "public", true, data.NewAnyValue(s.source.Duration)), true
	}
	return nil, false
}

func (s *RunningScriptClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Name":     node.NewProperty(nil, "Name", "public", true, data.NewAnyValue(nil)),
		"Command":  node.NewProperty(nil, "Command", "public", true, data.NewAnyValue(nil)),
		"Duration": node.NewProperty(nil, "Duration", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *RunningScriptClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Name":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Name = val
		return nil
	case "Command":
		val, err := utils.Convert[[]string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Command = val
		return nil
	case "Duration":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Duration = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
