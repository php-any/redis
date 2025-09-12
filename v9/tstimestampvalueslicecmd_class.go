package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTSTimestampValueSliceCmdClass() data.ClassStmt {
	return &TSTimestampValueSliceCmdClass{
		source:         nil,
		fullName:       &TSTimestampValueSliceCmdFullNameMethod{source: nil},
		args:           &TSTimestampValueSliceCmdArgsMethod{source: nil},
		result:         &TSTimestampValueSliceCmdResultMethod{source: nil},
		setErr:         &TSTimestampValueSliceCmdSetErrMethod{source: nil},
		setFirstKeyPos: &TSTimestampValueSliceCmdSetFirstKeyPosMethod{source: nil},
		string:         &TSTimestampValueSliceCmdStringMethod{source: nil},
		setVal:         &TSTimestampValueSliceCmdSetValMethod{source: nil},
		err:            &TSTimestampValueSliceCmdErrMethod{source: nil},
		name:           &TSTimestampValueSliceCmdNameMethod{source: nil},
		val:            &TSTimestampValueSliceCmdValMethod{source: nil},
	}
}

func NewTSTimestampValueSliceCmdClassFrom(source *v9src.TSTimestampValueSliceCmd) data.ClassStmt {
	return &TSTimestampValueSliceCmdClass{
		source:         source,
		setVal:         &TSTimestampValueSliceCmdSetValMethod{source: source},
		result:         &TSTimestampValueSliceCmdResultMethod{source: source},
		setErr:         &TSTimestampValueSliceCmdSetErrMethod{source: source},
		setFirstKeyPos: &TSTimestampValueSliceCmdSetFirstKeyPosMethod{source: source},
		string:         &TSTimestampValueSliceCmdStringMethod{source: source},
		args:           &TSTimestampValueSliceCmdArgsMethod{source: source},
		err:            &TSTimestampValueSliceCmdErrMethod{source: source},
		val:            &TSTimestampValueSliceCmdValMethod{source: source},
		fullName:       &TSTimestampValueSliceCmdFullNameMethod{source: source},
		name:           &TSTimestampValueSliceCmdNameMethod{source: source},
	}
}

type TSTimestampValueSliceCmdClass struct {
	node.Node
	source         *v9src.TSTimestampValueSliceCmd
	result         data.Method
	args           data.Method
	val            data.Method
	err            data.Method
	name           data.Method
	setErr         data.Method
	setFirstKeyPos data.Method
	setVal         data.Method
	string         data.Method
	fullName       data.Method
}

func (s *TSTimestampValueSliceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTSTimestampValueSliceCmdClassFrom(&v9src.TSTimestampValueSliceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *TSTimestampValueSliceCmdClass) GetName() string         { return "redis\\TSTimestampValueSliceCmd" }
func (s *TSTimestampValueSliceCmdClass) GetExtend() *string      { return nil }
func (s *TSTimestampValueSliceCmdClass) GetImplements() []string { return nil }
func (s *TSTimestampValueSliceCmdClass) AsString() string        { return "TSTimestampValueSliceCmd{}" }
func (s *TSTimestampValueSliceCmdClass) GetSource() any          { return s.source }
func (s *TSTimestampValueSliceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setVal":
		return s.setVal, true
	case "args":
		return s.args, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "setErr":
		return s.setErr, true
	case "string":
		return s.string, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "err":
		return s.err, true
	}
	return nil, false
}

func (s *TSTimestampValueSliceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.result,
		s.string,
		s.fullName,
		s.name,
		s.setFirstKeyPos,
		s.args,
		s.err,
		s.setErr,
		s.val,
		s.setVal,
	}
}

func (s *TSTimestampValueSliceCmdClass) GetConstruct() data.Method { return nil }

func (s *TSTimestampValueSliceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *TSTimestampValueSliceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *TSTimestampValueSliceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
