package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFunctionListCmdClass() data.ClassStmt {
	return &FunctionListCmdClass{
		source:         nil,
		setVal:         &FunctionListCmdSetValMethod{source: nil},
		first:          &FunctionListCmdFirstMethod{source: nil},
		setErr:         &FunctionListCmdSetErrMethod{source: nil},
		err:            &FunctionListCmdErrMethod{source: nil},
		fullName:       &FunctionListCmdFullNameMethod{source: nil},
		result:         &FunctionListCmdResultMethod{source: nil},
		setFirstKeyPos: &FunctionListCmdSetFirstKeyPosMethod{source: nil},
		args:           &FunctionListCmdArgsMethod{source: nil},
		name:           &FunctionListCmdNameMethod{source: nil},
		string:         &FunctionListCmdStringMethod{source: nil},
		val:            &FunctionListCmdValMethod{source: nil},
	}
}

func NewFunctionListCmdClassFrom(source *v9src.FunctionListCmd) data.ClassStmt {
	return &FunctionListCmdClass{
		source:         source,
		fullName:       &FunctionListCmdFullNameMethod{source: source},
		result:         &FunctionListCmdResultMethod{source: source},
		setErr:         &FunctionListCmdSetErrMethod{source: source},
		string:         &FunctionListCmdStringMethod{source: source},
		val:            &FunctionListCmdValMethod{source: source},
		err:            &FunctionListCmdErrMethod{source: source},
		first:          &FunctionListCmdFirstMethod{source: source},
		setVal:         &FunctionListCmdSetValMethod{source: source},
		args:           &FunctionListCmdArgsMethod{source: source},
		name:           &FunctionListCmdNameMethod{source: source},
		setFirstKeyPos: &FunctionListCmdSetFirstKeyPosMethod{source: source},
	}
}

type FunctionListCmdClass struct {
	node.Node
	source         *v9src.FunctionListCmd
	setFirstKeyPos data.Method
	setVal         data.Method
	val            data.Method
	err            data.Method
	first          data.Method
	string         data.Method
	args           data.Method
	name           data.Method
	result         data.Method
	setErr         data.Method
	fullName       data.Method
}

func (s *FunctionListCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFunctionListCmdClassFrom(&v9src.FunctionListCmd{}), ctx.CreateBaseContext()), nil
}

func (s *FunctionListCmdClass) GetName() string         { return "redis\\FunctionListCmd" }
func (s *FunctionListCmdClass) GetExtend() *string      { return nil }
func (s *FunctionListCmdClass) GetImplements() []string { return nil }
func (s *FunctionListCmdClass) AsString() string        { return "FunctionListCmd{}" }
func (s *FunctionListCmdClass) GetSource() any          { return s.source }
func (s *FunctionListCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "name":
		return s.name, true
	case "string":
		return s.string, true
	case "val":
		return s.val, true
	case "setVal":
		return s.setVal, true
	case "fullName":
		return s.fullName, true
	case "setErr":
		return s.setErr, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	case "first":
		return s.first, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	}
	return nil, false
}

func (s *FunctionListCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.val,
		s.result,
		s.setVal,
		s.string,
		s.err,
		s.first,
		s.name,
		s.setErr,
		s.setFirstKeyPos,
		s.args,
		s.fullName,
	}
}

func (s *FunctionListCmdClass) GetConstruct() data.Method { return nil }

func (s *FunctionListCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *FunctionListCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *FunctionListCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
