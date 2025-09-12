package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewStringStructMapCmdClass() data.ClassStmt {
	return &StringStructMapCmdClass{
		source:         nil,
		err:            &StringStructMapCmdErrMethod{source: nil},
		fullName:       &StringStructMapCmdFullNameMethod{source: nil},
		setVal:         &StringStructMapCmdSetValMethod{source: nil},
		string:         &StringStructMapCmdStringMethod{source: nil},
		args:           &StringStructMapCmdArgsMethod{source: nil},
		name:           &StringStructMapCmdNameMethod{source: nil},
		result:         &StringStructMapCmdResultMethod{source: nil},
		setErr:         &StringStructMapCmdSetErrMethod{source: nil},
		setFirstKeyPos: &StringStructMapCmdSetFirstKeyPosMethod{source: nil},
		val:            &StringStructMapCmdValMethod{source: nil},
	}
}

func NewStringStructMapCmdClassFrom(source *v9src.StringStructMapCmd) data.ClassStmt {
	return &StringStructMapCmdClass{
		source:         source,
		args:           &StringStructMapCmdArgsMethod{source: source},
		err:            &StringStructMapCmdErrMethod{source: source},
		setFirstKeyPos: &StringStructMapCmdSetFirstKeyPosMethod{source: source},
		string:         &StringStructMapCmdStringMethod{source: source},
		name:           &StringStructMapCmdNameMethod{source: source},
		setVal:         &StringStructMapCmdSetValMethod{source: source},
		fullName:       &StringStructMapCmdFullNameMethod{source: source},
		result:         &StringStructMapCmdResultMethod{source: source},
		setErr:         &StringStructMapCmdSetErrMethod{source: source},
		val:            &StringStructMapCmdValMethod{source: source},
	}
}

type StringStructMapCmdClass struct {
	node.Node
	source         *v9src.StringStructMapCmd
	args           data.Method
	name           data.Method
	err            data.Method
	result         data.Method
	setVal         data.Method
	string         data.Method
	val            data.Method
	setErr         data.Method
	fullName       data.Method
	setFirstKeyPos data.Method
}

func (s *StringStructMapCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewStringStructMapCmdClassFrom(&v9src.StringStructMapCmd{}), ctx.CreateBaseContext()), nil
}

func (s *StringStructMapCmdClass) GetName() string         { return "redis\\StringStructMapCmd" }
func (s *StringStructMapCmdClass) GetExtend() *string      { return nil }
func (s *StringStructMapCmdClass) GetImplements() []string { return nil }
func (s *StringStructMapCmdClass) AsString() string        { return "StringStructMapCmd{}" }
func (s *StringStructMapCmdClass) GetSource() any          { return s.source }
func (s *StringStructMapCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "val":
		return s.val, true
	case "err":
		return s.err, true
	case "string":
		return s.string, true
	case "args":
		return s.args, true
	case "setVal":
		return s.setVal, true
	case "fullName":
		return s.fullName, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "name":
		return s.name, true
	case "setErr":
		return s.setErr, true
	}
	return nil, false
}

func (s *StringStructMapCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.result,
		s.val,
		s.setErr,
		s.setFirstKeyPos,
		s.string,
		s.err,
		s.fullName,
		s.name,
		s.setVal,
		s.args,
	}
}

func (s *StringStructMapCmdClass) GetConstruct() data.Method { return nil }

func (s *StringStructMapCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *StringStructMapCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *StringStructMapCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
