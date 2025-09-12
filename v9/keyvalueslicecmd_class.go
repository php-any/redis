package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewKeyValueSliceCmdClass() data.ClassStmt {
	return &KeyValueSliceCmdClass{
		source:         nil,
		setErr:         &KeyValueSliceCmdSetErrMethod{source: nil},
		args:           &KeyValueSliceCmdArgsMethod{source: nil},
		result:         &KeyValueSliceCmdResultMethod{source: nil},
		err:            &KeyValueSliceCmdErrMethod{source: nil},
		setFirstKeyPos: &KeyValueSliceCmdSetFirstKeyPosMethod{source: nil},
		string:         &KeyValueSliceCmdStringMethod{source: nil},
		name:           &KeyValueSliceCmdNameMethod{source: nil},
		setVal:         &KeyValueSliceCmdSetValMethod{source: nil},
		val:            &KeyValueSliceCmdValMethod{source: nil},
		fullName:       &KeyValueSliceCmdFullNameMethod{source: nil},
	}
}

func NewKeyValueSliceCmdClassFrom(source *v9src.KeyValueSliceCmd) data.ClassStmt {
	return &KeyValueSliceCmdClass{
		source:         source,
		setFirstKeyPos: &KeyValueSliceCmdSetFirstKeyPosMethod{source: source},
		args:           &KeyValueSliceCmdArgsMethod{source: source},
		err:            &KeyValueSliceCmdErrMethod{source: source},
		result:         &KeyValueSliceCmdResultMethod{source: source},
		string:         &KeyValueSliceCmdStringMethod{source: source},
		val:            &KeyValueSliceCmdValMethod{source: source},
		fullName:       &KeyValueSliceCmdFullNameMethod{source: source},
		name:           &KeyValueSliceCmdNameMethod{source: source},
		setErr:         &KeyValueSliceCmdSetErrMethod{source: source},
		setVal:         &KeyValueSliceCmdSetValMethod{source: source},
	}
}

type KeyValueSliceCmdClass struct {
	node.Node
	source         *v9src.KeyValueSliceCmd
	string         data.Method
	args           data.Method
	result         data.Method
	setVal         data.Method
	val            data.Method
	name           data.Method
	err            data.Method
	setErr         data.Method
	setFirstKeyPos data.Method
	fullName       data.Method
}

func (s *KeyValueSliceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewKeyValueSliceCmdClassFrom(&v9src.KeyValueSliceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *KeyValueSliceCmdClass) GetName() string         { return "redis\\KeyValueSliceCmd" }
func (s *KeyValueSliceCmdClass) GetExtend() *string      { return nil }
func (s *KeyValueSliceCmdClass) GetImplements() []string { return nil }
func (s *KeyValueSliceCmdClass) AsString() string        { return "KeyValueSliceCmd{}" }
func (s *KeyValueSliceCmdClass) GetSource() any          { return s.source }
func (s *KeyValueSliceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "name":
		return s.name, true
	case "result":
		return s.result, true
	case "string":
		return s.string, true
	case "args":
		return s.args, true
	case "setVal":
		return s.setVal, true
	case "err":
		return s.err, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "fullName":
		return s.fullName, true
	case "setErr":
		return s.setErr, true
	}
	return nil, false
}

func (s *KeyValueSliceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.val,
		s.setFirstKeyPos,
		s.err,
		s.name,
		s.result,
		s.fullName,
		s.setErr,
		s.args,
		s.setVal,
		s.string,
	}
}

func (s *KeyValueSliceCmdClass) GetConstruct() data.Method { return nil }

func (s *KeyValueSliceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *KeyValueSliceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *KeyValueSliceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
