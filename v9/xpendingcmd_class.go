package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXPendingCmdClass() data.ClassStmt {
	return &XPendingCmdClass{
		source:         nil,
		name:           &XPendingCmdNameMethod{source: nil},
		setFirstKeyPos: &XPendingCmdSetFirstKeyPosMethod{source: nil},
		string:         &XPendingCmdStringMethod{source: nil},
		fullName:       &XPendingCmdFullNameMethod{source: nil},
		result:         &XPendingCmdResultMethod{source: nil},
		val:            &XPendingCmdValMethod{source: nil},
		err:            &XPendingCmdErrMethod{source: nil},
		setVal:         &XPendingCmdSetValMethod{source: nil},
		setErr:         &XPendingCmdSetErrMethod{source: nil},
		args:           &XPendingCmdArgsMethod{source: nil},
	}
}

func NewXPendingCmdClassFrom(source *v9src.XPendingCmd) data.ClassStmt {
	return &XPendingCmdClass{
		source:         source,
		string:         &XPendingCmdStringMethod{source: source},
		fullName:       &XPendingCmdFullNameMethod{source: source},
		result:         &XPendingCmdResultMethod{source: source},
		setFirstKeyPos: &XPendingCmdSetFirstKeyPosMethod{source: source},
		setVal:         &XPendingCmdSetValMethod{source: source},
		val:            &XPendingCmdValMethod{source: source},
		args:           &XPendingCmdArgsMethod{source: source},
		err:            &XPendingCmdErrMethod{source: source},
		name:           &XPendingCmdNameMethod{source: source},
		setErr:         &XPendingCmdSetErrMethod{source: source},
	}
}

type XPendingCmdClass struct {
	node.Node
	source         *v9src.XPendingCmd
	setFirstKeyPos data.Method
	name           data.Method
	string         data.Method
	args           data.Method
	result         data.Method
	setErr         data.Method
	setVal         data.Method
	val            data.Method
	fullName       data.Method
	err            data.Method
}

func (s *XPendingCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXPendingCmdClassFrom(&v9src.XPendingCmd{}), ctx.CreateBaseContext()), nil
}

func (s *XPendingCmdClass) GetName() string         { return "redis\\XPendingCmd" }
func (s *XPendingCmdClass) GetExtend() *string      { return nil }
func (s *XPendingCmdClass) GetImplements() []string { return nil }
func (s *XPendingCmdClass) AsString() string        { return "XPendingCmd{}" }
func (s *XPendingCmdClass) GetSource() any          { return s.source }
func (s *XPendingCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "string":
		return s.string, true
	case "args":
		return s.args, true
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "fullName":
		return s.fullName, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "setVal":
		return s.setVal, true
	case "err":
		return s.err, true
	case "val":
		return s.val, true
	case "name":
		return s.name, true
	}
	return nil, false
}

func (s *XPendingCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.args,
		s.fullName,
		s.setFirstKeyPos,
		s.val,
		s.err,
		s.result,
		s.name,
		s.setErr,
		s.setVal,
		s.string,
	}
}

func (s *XPendingCmdClass) GetConstruct() data.Method { return nil }

func (s *XPendingCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *XPendingCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *XPendingCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
