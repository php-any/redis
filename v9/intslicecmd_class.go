package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewIntSliceCmdClass() data.ClassStmt {
	return &IntSliceCmdClass{
		source:         nil,
		args:           &IntSliceCmdArgsMethod{source: nil},
		err:            &IntSliceCmdErrMethod{source: nil},
		fullName:       &IntSliceCmdFullNameMethod{source: nil},
		setFirstKeyPos: &IntSliceCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &IntSliceCmdSetValMethod{source: nil},
		name:           &IntSliceCmdNameMethod{source: nil},
		result:         &IntSliceCmdResultMethod{source: nil},
		setErr:         &IntSliceCmdSetErrMethod{source: nil},
		string:         &IntSliceCmdStringMethod{source: nil},
		val:            &IntSliceCmdValMethod{source: nil},
	}
}

func NewIntSliceCmdClassFrom(source *v9src.IntSliceCmd) data.ClassStmt {
	return &IntSliceCmdClass{
		source:         source,
		fullName:       &IntSliceCmdFullNameMethod{source: source},
		setErr:         &IntSliceCmdSetErrMethod{source: source},
		string:         &IntSliceCmdStringMethod{source: source},
		val:            &IntSliceCmdValMethod{source: source},
		err:            &IntSliceCmdErrMethod{source: source},
		name:           &IntSliceCmdNameMethod{source: source},
		setFirstKeyPos: &IntSliceCmdSetFirstKeyPosMethod{source: source},
		args:           &IntSliceCmdArgsMethod{source: source},
		result:         &IntSliceCmdResultMethod{source: source},
		setVal:         &IntSliceCmdSetValMethod{source: source},
	}
}

type IntSliceCmdClass struct {
	node.Node
	source         *v9src.IntSliceCmd
	fullName       data.Method
	setFirstKeyPos data.Method
	setVal         data.Method
	string         data.Method
	args           data.Method
	name           data.Method
	result         data.Method
	setErr         data.Method
	val            data.Method
	err            data.Method
}

func (s *IntSliceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewIntSliceCmdClassFrom(&v9src.IntSliceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *IntSliceCmdClass) GetName() string         { return "redis\\IntSliceCmd" }
func (s *IntSliceCmdClass) GetExtend() *string      { return nil }
func (s *IntSliceCmdClass) GetImplements() []string { return nil }
func (s *IntSliceCmdClass) AsString() string        { return "IntSliceCmd{}" }
func (s *IntSliceCmdClass) GetSource() any          { return s.source }
func (s *IntSliceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setErr":
		return s.setErr, true
	case "args":
		return s.args, true
	case "fullName":
		return s.fullName, true
	case "val":
		return s.val, true
	case "err":
		return s.err, true
	case "name":
		return s.name, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	case "result":
		return s.result, true
	}
	return nil, false
}

func (s *IntSliceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setFirstKeyPos,
		s.fullName,
		s.val,
		s.result,
		s.setErr,
		s.setVal,
		s.string,
		s.args,
		s.err,
		s.name,
	}
}

func (s *IntSliceCmdClass) GetConstruct() data.Method { return nil }

func (s *IntSliceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *IntSliceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *IntSliceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
