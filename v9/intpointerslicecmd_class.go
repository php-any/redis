package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewIntPointerSliceCmdClass() data.ClassStmt {
	return &IntPointerSliceCmdClass{
		source:         nil,
		args:           &IntPointerSliceCmdArgsMethod{source: nil},
		setErr:         &IntPointerSliceCmdSetErrMethod{source: nil},
		setFirstKeyPos: &IntPointerSliceCmdSetFirstKeyPosMethod{source: nil},
		err:            &IntPointerSliceCmdErrMethod{source: nil},
		result:         &IntPointerSliceCmdResultMethod{source: nil},
		val:            &IntPointerSliceCmdValMethod{source: nil},
		setVal:         &IntPointerSliceCmdSetValMethod{source: nil},
		string:         &IntPointerSliceCmdStringMethod{source: nil},
		fullName:       &IntPointerSliceCmdFullNameMethod{source: nil},
		name:           &IntPointerSliceCmdNameMethod{source: nil},
	}
}

func NewIntPointerSliceCmdClassFrom(source *v9src.IntPointerSliceCmd) data.ClassStmt {
	return &IntPointerSliceCmdClass{
		source:         source,
		string:         &IntPointerSliceCmdStringMethod{source: source},
		val:            &IntPointerSliceCmdValMethod{source: source},
		args:           &IntPointerSliceCmdArgsMethod{source: source},
		result:         &IntPointerSliceCmdResultMethod{source: source},
		setErr:         &IntPointerSliceCmdSetErrMethod{source: source},
		fullName:       &IntPointerSliceCmdFullNameMethod{source: source},
		name:           &IntPointerSliceCmdNameMethod{source: source},
		setFirstKeyPos: &IntPointerSliceCmdSetFirstKeyPosMethod{source: source},
		setVal:         &IntPointerSliceCmdSetValMethod{source: source},
		err:            &IntPointerSliceCmdErrMethod{source: source},
	}
}

type IntPointerSliceCmdClass struct {
	node.Node
	source         *v9src.IntPointerSliceCmd
	setFirstKeyPos data.Method
	string         data.Method
	val            data.Method
	name           data.Method
	result         data.Method
	setErr         data.Method
	setVal         data.Method
	err            data.Method
	fullName       data.Method
	args           data.Method
}

func (s *IntPointerSliceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewIntPointerSliceCmdClassFrom(&v9src.IntPointerSliceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *IntPointerSliceCmdClass) GetName() string         { return "redis\\IntPointerSliceCmd" }
func (s *IntPointerSliceCmdClass) GetExtend() *string      { return nil }
func (s *IntPointerSliceCmdClass) GetImplements() []string { return nil }
func (s *IntPointerSliceCmdClass) AsString() string        { return "IntPointerSliceCmd{}" }
func (s *IntPointerSliceCmdClass) GetSource() any          { return s.source }
func (s *IntPointerSliceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	case "fullName":
		return s.fullName, true
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "args":
		return s.args, true
	case "name":
		return s.name, true
	case "val":
		return s.val, true
	case "err":
		return s.err, true
	}
	return nil, false
}

func (s *IntPointerSliceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.err,
		s.fullName,
		s.name,
		s.result,
		s.setErr,
		s.args,
		s.string,
		s.val,
		s.setFirstKeyPos,
		s.setVal,
	}
}

func (s *IntPointerSliceCmdClass) GetConstruct() data.Method { return nil }

func (s *IntPointerSliceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *IntPointerSliceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *IntPointerSliceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
