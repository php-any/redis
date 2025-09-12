package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewIntCmdClass() data.ClassStmt {
	return &IntCmdClass{
		source:         nil,
		val:            &IntCmdValMethod{source: nil},
		err:            &IntCmdErrMethod{source: nil},
		result:         &IntCmdResultMethod{source: nil},
		fullName:       &IntCmdFullNameMethod{source: nil},
		setFirstKeyPos: &IntCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &IntCmdSetValMethod{source: nil},
		uint64:         &IntCmdUint64Method{source: nil},
		name:           &IntCmdNameMethod{source: nil},
		setErr:         &IntCmdSetErrMethod{source: nil},
		string:         &IntCmdStringMethod{source: nil},
		args:           &IntCmdArgsMethod{source: nil},
	}
}

func NewIntCmdClassFrom(source *v9src.IntCmd) data.ClassStmt {
	return &IntCmdClass{
		source:         source,
		uint64:         &IntCmdUint64Method{source: source},
		fullName:       &IntCmdFullNameMethod{source: source},
		setFirstKeyPos: &IntCmdSetFirstKeyPosMethod{source: source},
		setErr:         &IntCmdSetErrMethod{source: source},
		setVal:         &IntCmdSetValMethod{source: source},
		val:            &IntCmdValMethod{source: source},
		args:           &IntCmdArgsMethod{source: source},
		err:            &IntCmdErrMethod{source: source},
		name:           &IntCmdNameMethod{source: source},
		result:         &IntCmdResultMethod{source: source},
		string:         &IntCmdStringMethod{source: source},
	}
}

type IntCmdClass struct {
	node.Node
	source         *v9src.IntCmd
	setFirstKeyPos data.Method
	uint64         data.Method
	err            data.Method
	setVal         data.Method
	args           data.Method
	string         data.Method
	fullName       data.Method
	name           data.Method
	result         data.Method
	setErr         data.Method
	val            data.Method
}

func (s *IntCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewIntCmdClassFrom(&v9src.IntCmd{}), ctx.CreateBaseContext()), nil
}

func (s *IntCmdClass) GetName() string         { return "redis\\IntCmd" }
func (s *IntCmdClass) GetExtend() *string      { return nil }
func (s *IntCmdClass) GetImplements() []string { return nil }
func (s *IntCmdClass) AsString() string        { return "IntCmd{}" }
func (s *IntCmdClass) GetSource() any          { return s.source }
func (s *IntCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "err":
		return s.err, true
	case "setErr":
		return s.setErr, true
	case "setVal":
		return s.setVal, true
	case "args":
		return s.args, true
	case "result":
		return s.result, true
	case "string":
		return s.string, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "uint64":
		return s.uint64, true
	case "val":
		return s.val, true
	}
	return nil, false
}

func (s *IntCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.name,
		s.setFirstKeyPos,
		s.string,
		s.result,
		s.setErr,
		s.setVal,
		s.val,
		s.args,
		s.err,
		s.fullName,
		s.uint64,
	}
}

func (s *IntCmdClass) GetConstruct() data.Method { return nil }

func (s *IntCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *IntCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *IntCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
