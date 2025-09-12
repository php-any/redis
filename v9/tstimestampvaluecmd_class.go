package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTSTimestampValueCmdClass() data.ClassStmt {
	return &TSTimestampValueCmdClass{
		source:         nil,
		setFirstKeyPos: &TSTimestampValueCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &TSTimestampValueCmdSetValMethod{source: nil},
		setErr:         &TSTimestampValueCmdSetErrMethod{source: nil},
		val:            &TSTimestampValueCmdValMethod{source: nil},
		err:            &TSTimestampValueCmdErrMethod{source: nil},
		name:           &TSTimestampValueCmdNameMethod{source: nil},
		string:         &TSTimestampValueCmdStringMethod{source: nil},
		fullName:       &TSTimestampValueCmdFullNameMethod{source: nil},
		args:           &TSTimestampValueCmdArgsMethod{source: nil},
		result:         &TSTimestampValueCmdResultMethod{source: nil},
	}
}

func NewTSTimestampValueCmdClassFrom(source *v9src.TSTimestampValueCmd) data.ClassStmt {
	return &TSTimestampValueCmdClass{
		source:         source,
		err:            &TSTimestampValueCmdErrMethod{source: source},
		val:            &TSTimestampValueCmdValMethod{source: source},
		name:           &TSTimestampValueCmdNameMethod{source: source},
		result:         &TSTimestampValueCmdResultMethod{source: source},
		setErr:         &TSTimestampValueCmdSetErrMethod{source: source},
		fullName:       &TSTimestampValueCmdFullNameMethod{source: source},
		string:         &TSTimestampValueCmdStringMethod{source: source},
		setFirstKeyPos: &TSTimestampValueCmdSetFirstKeyPosMethod{source: source},
		setVal:         &TSTimestampValueCmdSetValMethod{source: source},
		args:           &TSTimestampValueCmdArgsMethod{source: source},
	}
}

type TSTimestampValueCmdClass struct {
	node.Node
	source         *v9src.TSTimestampValueCmd
	setErr         data.Method
	setVal         data.Method
	val            data.Method
	result         data.Method
	setFirstKeyPos data.Method
	string         data.Method
	args           data.Method
	err            data.Method
	fullName       data.Method
	name           data.Method
}

func (s *TSTimestampValueCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTSTimestampValueCmdClassFrom(&v9src.TSTimestampValueCmd{}), ctx.CreateBaseContext()), nil
}

func (s *TSTimestampValueCmdClass) GetName() string         { return "redis\\TSTimestampValueCmd" }
func (s *TSTimestampValueCmdClass) GetExtend() *string      { return nil }
func (s *TSTimestampValueCmdClass) GetImplements() []string { return nil }
func (s *TSTimestampValueCmdClass) AsString() string        { return "TSTimestampValueCmd{}" }
func (s *TSTimestampValueCmdClass) GetSource() any          { return s.source }
func (s *TSTimestampValueCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "setErr":
		return s.setErr, true
	case "val":
		return s.val, true
	case "result":
		return s.result, true
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	}
	return nil, false
}

func (s *TSTimestampValueCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setErr,
		s.fullName,
		s.setVal,
		s.string,
		s.val,
		s.args,
		s.name,
		s.setFirstKeyPos,
		s.err,
		s.result,
	}
}

func (s *TSTimestampValueCmdClass) GetConstruct() data.Method { return nil }

func (s *TSTimestampValueCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *TSTimestampValueCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *TSTimestampValueCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
