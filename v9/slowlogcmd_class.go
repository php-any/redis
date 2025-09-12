package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewSlowLogCmdClass() data.ClassStmt {
	return &SlowLogCmdClass{
		source:         nil,
		result:         &SlowLogCmdResultMethod{source: nil},
		setFirstKeyPos: &SlowLogCmdSetFirstKeyPosMethod{source: nil},
		string:         &SlowLogCmdStringMethod{source: nil},
		setErr:         &SlowLogCmdSetErrMethod{source: nil},
		setVal:         &SlowLogCmdSetValMethod{source: nil},
		val:            &SlowLogCmdValMethod{source: nil},
		fullName:       &SlowLogCmdFullNameMethod{source: nil},
		name:           &SlowLogCmdNameMethod{source: nil},
		args:           &SlowLogCmdArgsMethod{source: nil},
		err:            &SlowLogCmdErrMethod{source: nil},
	}
}

func NewSlowLogCmdClassFrom(source *v9src.SlowLogCmd) data.ClassStmt {
	return &SlowLogCmdClass{
		source:         source,
		setErr:         &SlowLogCmdSetErrMethod{source: source},
		string:         &SlowLogCmdStringMethod{source: source},
		args:           &SlowLogCmdArgsMethod{source: source},
		name:           &SlowLogCmdNameMethod{source: source},
		setVal:         &SlowLogCmdSetValMethod{source: source},
		val:            &SlowLogCmdValMethod{source: source},
		err:            &SlowLogCmdErrMethod{source: source},
		result:         &SlowLogCmdResultMethod{source: source},
		setFirstKeyPos: &SlowLogCmdSetFirstKeyPosMethod{source: source},
		fullName:       &SlowLogCmdFullNameMethod{source: source},
	}
}

type SlowLogCmdClass struct {
	node.Node
	source         *v9src.SlowLogCmd
	val            data.Method
	fullName       data.Method
	args           data.Method
	setFirstKeyPos data.Method
	string         data.Method
	err            data.Method
	name           data.Method
	result         data.Method
	setErr         data.Method
	setVal         data.Method
}

func (s *SlowLogCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewSlowLogCmdClassFrom(&v9src.SlowLogCmd{}), ctx.CreateBaseContext()), nil
}

func (s *SlowLogCmdClass) GetName() string         { return "redis\\SlowLogCmd" }
func (s *SlowLogCmdClass) GetExtend() *string      { return nil }
func (s *SlowLogCmdClass) GetImplements() []string { return nil }
func (s *SlowLogCmdClass) AsString() string        { return "SlowLogCmd{}" }
func (s *SlowLogCmdClass) GetSource() any          { return s.source }
func (s *SlowLogCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "string":
		return s.string, true
	case "err":
		return s.err, true
	case "setVal":
		return s.setVal, true
	case "args":
		return s.args, true
	case "result":
		return s.result, true
	case "fullName":
		return s.fullName, true
	case "setErr":
		return s.setErr, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "name":
		return s.name, true
	}
	return nil, false
}

func (s *SlowLogCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.name,
		s.string,
		s.val,
		s.args,
		s.fullName,
		s.setErr,
		s.setFirstKeyPos,
		s.err,
		s.result,
		s.setVal,
	}
}

func (s *SlowLogCmdClass) GetConstruct() data.Method { return nil }

func (s *SlowLogCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *SlowLogCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *SlowLogCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
