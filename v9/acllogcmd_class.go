package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewACLLogCmdClass() data.ClassStmt {
	return &ACLLogCmdClass{
		source:         nil,
		err:            &ACLLogCmdErrMethod{source: nil},
		fullName:       &ACLLogCmdFullNameMethod{source: nil},
		string:         &ACLLogCmdStringMethod{source: nil},
		val:            &ACLLogCmdValMethod{source: nil},
		args:           &ACLLogCmdArgsMethod{source: nil},
		setErr:         &ACLLogCmdSetErrMethod{source: nil},
		name:           &ACLLogCmdNameMethod{source: nil},
		result:         &ACLLogCmdResultMethod{source: nil},
		setVal:         &ACLLogCmdSetValMethod{source: nil},
		setFirstKeyPos: &ACLLogCmdSetFirstKeyPosMethod{source: nil},
	}
}

func NewACLLogCmdClassFrom(source *v9src.ACLLogCmd) data.ClassStmt {
	return &ACLLogCmdClass{
		source:         source,
		string:         &ACLLogCmdStringMethod{source: source},
		fullName:       &ACLLogCmdFullNameMethod{source: source},
		setErr:         &ACLLogCmdSetErrMethod{source: source},
		args:           &ACLLogCmdArgsMethod{source: source},
		setFirstKeyPos: &ACLLogCmdSetFirstKeyPosMethod{source: source},
		val:            &ACLLogCmdValMethod{source: source},
		err:            &ACLLogCmdErrMethod{source: source},
		name:           &ACLLogCmdNameMethod{source: source},
		setVal:         &ACLLogCmdSetValMethod{source: source},
		result:         &ACLLogCmdResultMethod{source: source},
	}
}

type ACLLogCmdClass struct {
	node.Node
	source         *v9src.ACLLogCmd
	args           data.Method
	name           data.Method
	result         data.Method
	setFirstKeyPos data.Method
	val            data.Method
	err            data.Method
	fullName       data.Method
	setErr         data.Method
	setVal         data.Method
	string         data.Method
}

func (s *ACLLogCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewACLLogCmdClassFrom(&v9src.ACLLogCmd{}), ctx.CreateBaseContext()), nil
}

func (s *ACLLogCmdClass) GetName() string         { return "redis\\ACLLogCmd" }
func (s *ACLLogCmdClass) GetExtend() *string      { return nil }
func (s *ACLLogCmdClass) GetImplements() []string { return nil }
func (s *ACLLogCmdClass) AsString() string        { return "ACLLogCmd{}" }
func (s *ACLLogCmdClass) GetSource() any          { return s.source }
func (s *ACLLogCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "name":
		return s.name, true
	case "fullName":
		return s.fullName, true
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "string":
		return s.string, true
	case "val":
		return s.val, true
	case "err":
		return s.err, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "setVal":
		return s.setVal, true
	case "args":
		return s.args, true
	}
	return nil, false
}

func (s *ACLLogCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.val,
		s.result,
		s.err,
		s.name,
		s.setErr,
		s.setFirstKeyPos,
		s.string,
		s.args,
		s.setVal,
		s.fullName,
	}
}

func (s *ACLLogCmdClass) GetConstruct() data.Method { return nil }

func (s *ACLLogCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *ACLLogCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *ACLLogCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
