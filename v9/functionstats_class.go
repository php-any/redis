package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFunctionStatsClass() data.ClassStmt {
	return &FunctionStatsClass{
		source:            nil,
		allRunningScripts: &FunctionStatsAllRunningScriptsMethod{source: nil},
		running:           &FunctionStatsRunningMethod{source: nil},
		runningScript:     &FunctionStatsRunningScriptMethod{source: nil},
	}
}

func NewFunctionStatsClassFrom(source *v9src.FunctionStats) data.ClassStmt {
	return &FunctionStatsClass{
		source:            source,
		allRunningScripts: &FunctionStatsAllRunningScriptsMethod{source: source},
		running:           &FunctionStatsRunningMethod{source: source},
		runningScript:     &FunctionStatsRunningScriptMethod{source: source},
	}
}

type FunctionStatsClass struct {
	node.Node
	source            *v9src.FunctionStats
	allRunningScripts data.Method
	running           data.Method
	runningScript     data.Method
}

func (s *FunctionStatsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFunctionStatsClassFrom(&v9src.FunctionStats{}), ctx.CreateBaseContext()), nil
}

func (s *FunctionStatsClass) GetName() string         { return "redis\\FunctionStats" }
func (s *FunctionStatsClass) GetExtend() *string      { return nil }
func (s *FunctionStatsClass) GetImplements() []string { return nil }
func (s *FunctionStatsClass) AsString() string        { return "FunctionStats{}" }
func (s *FunctionStatsClass) GetSource() any          { return s.source }
func (s *FunctionStatsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "allRunningScripts":
		return s.allRunningScripts, true
	case "running":
		return s.running, true
	case "runningScript":
		return s.runningScript, true
	}
	return nil, false
}

func (s *FunctionStatsClass) GetMethods() []data.Method {
	return []data.Method{
		s.allRunningScripts,
		s.running,
		s.runningScript,
	}
}

func (s *FunctionStatsClass) GetConstruct() data.Method { return nil }

func (s *FunctionStatsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Engines":
		return node.NewProperty(nil, "Engines", "public", true, data.NewAnyValue(s.source.Engines)), true
	}
	return nil, false
}

func (s *FunctionStatsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Engines": node.NewProperty(nil, "Engines", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FunctionStatsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Engines":
		val, err := utils.Convert[[]v9src.Engine](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Engines = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
