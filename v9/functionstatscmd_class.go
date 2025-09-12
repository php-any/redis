package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFunctionStatsCmdClass() data.ClassStmt {
	return &FunctionStatsCmdClass{
		source:         nil,
		fullName:       &FunctionStatsCmdFullNameMethod{source: nil},
		name:           &FunctionStatsCmdNameMethod{source: nil},
		setVal:         &FunctionStatsCmdSetValMethod{source: nil},
		err:            &FunctionStatsCmdErrMethod{source: nil},
		setFirstKeyPos: &FunctionStatsCmdSetFirstKeyPosMethod{source: nil},
		val:            &FunctionStatsCmdValMethod{source: nil},
		setErr:         &FunctionStatsCmdSetErrMethod{source: nil},
		args:           &FunctionStatsCmdArgsMethod{source: nil},
		result:         &FunctionStatsCmdResultMethod{source: nil},
		string:         &FunctionStatsCmdStringMethod{source: nil},
	}
}

func NewFunctionStatsCmdClassFrom(source *v9src.FunctionStatsCmd) data.ClassStmt {
	return &FunctionStatsCmdClass{
		source:         source,
		err:            &FunctionStatsCmdErrMethod{source: source},
		result:         &FunctionStatsCmdResultMethod{source: source},
		setVal:         &FunctionStatsCmdSetValMethod{source: source},
		string:         &FunctionStatsCmdStringMethod{source: source},
		setErr:         &FunctionStatsCmdSetErrMethod{source: source},
		setFirstKeyPos: &FunctionStatsCmdSetFirstKeyPosMethod{source: source},
		val:            &FunctionStatsCmdValMethod{source: source},
		fullName:       &FunctionStatsCmdFullNameMethod{source: source},
		args:           &FunctionStatsCmdArgsMethod{source: source},
		name:           &FunctionStatsCmdNameMethod{source: source},
	}
}

type FunctionStatsCmdClass struct {
	node.Node
	source         *v9src.FunctionStatsCmd
	setFirstKeyPos data.Method
	string         data.Method
	result         data.Method
	setErr         data.Method
	setVal         data.Method
	val            data.Method
	args           data.Method
	name           data.Method
	err            data.Method
	fullName       data.Method
}

func (s *FunctionStatsCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFunctionStatsCmdClassFrom(&v9src.FunctionStatsCmd{}), ctx.CreateBaseContext()), nil
}

func (s *FunctionStatsCmdClass) GetName() string         { return "redis\\FunctionStatsCmd" }
func (s *FunctionStatsCmdClass) GetExtend() *string      { return nil }
func (s *FunctionStatsCmdClass) GetImplements() []string { return nil }
func (s *FunctionStatsCmdClass) AsString() string        { return "FunctionStatsCmd{}" }
func (s *FunctionStatsCmdClass) GetSource() any          { return s.source }
func (s *FunctionStatsCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	case "setErr":
		return s.setErr, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "name":
		return s.name, true
	case "fullName":
		return s.fullName, true
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	case "result":
		return s.result, true
	}
	return nil, false
}

func (s *FunctionStatsCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.string,
		s.fullName,
		s.result,
		s.val,
		s.setErr,
		s.setFirstKeyPos,
		s.args,
		s.err,
		s.setVal,
		s.name,
	}
}

func (s *FunctionStatsCmdClass) GetConstruct() data.Method { return nil }

func (s *FunctionStatsCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *FunctionStatsCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *FunctionStatsCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
