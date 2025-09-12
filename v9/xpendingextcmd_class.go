package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXPendingExtCmdClass() data.ClassStmt {
	return &XPendingExtCmdClass{
		source:         nil,
		err:            &XPendingExtCmdErrMethod{source: nil},
		string:         &XPendingExtCmdStringMethod{source: nil},
		setVal:         &XPendingExtCmdSetValMethod{source: nil},
		fullName:       &XPendingExtCmdFullNameMethod{source: nil},
		setErr:         &XPendingExtCmdSetErrMethod{source: nil},
		setFirstKeyPos: &XPendingExtCmdSetFirstKeyPosMethod{source: nil},
		val:            &XPendingExtCmdValMethod{source: nil},
		name:           &XPendingExtCmdNameMethod{source: nil},
		result:         &XPendingExtCmdResultMethod{source: nil},
		args:           &XPendingExtCmdArgsMethod{source: nil},
	}
}

func NewXPendingExtCmdClassFrom(source *v9src.XPendingExtCmd) data.ClassStmt {
	return &XPendingExtCmdClass{
		source:         source,
		fullName:       &XPendingExtCmdFullNameMethod{source: source},
		name:           &XPendingExtCmdNameMethod{source: source},
		result:         &XPendingExtCmdResultMethod{source: source},
		setFirstKeyPos: &XPendingExtCmdSetFirstKeyPosMethod{source: source},
		val:            &XPendingExtCmdValMethod{source: source},
		err:            &XPendingExtCmdErrMethod{source: source},
		string:         &XPendingExtCmdStringMethod{source: source},
		args:           &XPendingExtCmdArgsMethod{source: source},
		setErr:         &XPendingExtCmdSetErrMethod{source: source},
		setVal:         &XPendingExtCmdSetValMethod{source: source},
	}
}

type XPendingExtCmdClass struct {
	node.Node
	source         *v9src.XPendingExtCmd
	setVal         data.Method
	err            data.Method
	setFirstKeyPos data.Method
	val            data.Method
	fullName       data.Method
	result         data.Method
	args           data.Method
	name           data.Method
	setErr         data.Method
	string         data.Method
}

func (s *XPendingExtCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXPendingExtCmdClassFrom(&v9src.XPendingExtCmd{}), ctx.CreateBaseContext()), nil
}

func (s *XPendingExtCmdClass) GetName() string         { return "redis\\XPendingExtCmd" }
func (s *XPendingExtCmdClass) GetExtend() *string      { return nil }
func (s *XPendingExtCmdClass) GetImplements() []string { return nil }
func (s *XPendingExtCmdClass) AsString() string        { return "XPendingExtCmd{}" }
func (s *XPendingExtCmdClass) GetSource() any          { return s.source }
func (s *XPendingExtCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "val":
		return s.val, true
	}
	return nil, false
}

func (s *XPendingExtCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.fullName,
		s.setFirstKeyPos,
		s.result,
		s.setVal,
		s.name,
		s.setErr,
		s.string,
		s.val,
		s.args,
		s.err,
	}
}

func (s *XPendingExtCmdClass) GetConstruct() data.Method { return nil }

func (s *XPendingExtCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *XPendingExtCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *XPendingExtCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
