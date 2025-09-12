package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewKeyFlagsCmdClass() data.ClassStmt {
	return &KeyFlagsCmdClass{
		source:         nil,
		val:            &KeyFlagsCmdValMethod{source: nil},
		args:           &KeyFlagsCmdArgsMethod{source: nil},
		string:         &KeyFlagsCmdStringMethod{source: nil},
		fullName:       &KeyFlagsCmdFullNameMethod{source: nil},
		name:           &KeyFlagsCmdNameMethod{source: nil},
		result:         &KeyFlagsCmdResultMethod{source: nil},
		setErr:         &KeyFlagsCmdSetErrMethod{source: nil},
		setFirstKeyPos: &KeyFlagsCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &KeyFlagsCmdSetValMethod{source: nil},
		err:            &KeyFlagsCmdErrMethod{source: nil},
	}
}

func NewKeyFlagsCmdClassFrom(source *v9src.KeyFlagsCmd) data.ClassStmt {
	return &KeyFlagsCmdClass{
		source:         source,
		args:           &KeyFlagsCmdArgsMethod{source: source},
		setVal:         &KeyFlagsCmdSetValMethod{source: source},
		setErr:         &KeyFlagsCmdSetErrMethod{source: source},
		err:            &KeyFlagsCmdErrMethod{source: source},
		fullName:       &KeyFlagsCmdFullNameMethod{source: source},
		result:         &KeyFlagsCmdResultMethod{source: source},
		string:         &KeyFlagsCmdStringMethod{source: source},
		val:            &KeyFlagsCmdValMethod{source: source},
		name:           &KeyFlagsCmdNameMethod{source: source},
		setFirstKeyPos: &KeyFlagsCmdSetFirstKeyPosMethod{source: source},
	}
}

type KeyFlagsCmdClass struct {
	node.Node
	source         *v9src.KeyFlagsCmd
	setFirstKeyPos data.Method
	val            data.Method
	name           data.Method
	string         data.Method
	args           data.Method
	err            data.Method
	result         data.Method
	setVal         data.Method
	fullName       data.Method
	setErr         data.Method
}

func (s *KeyFlagsCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewKeyFlagsCmdClassFrom(&v9src.KeyFlagsCmd{}), ctx.CreateBaseContext()), nil
}

func (s *KeyFlagsCmdClass) GetName() string         { return "redis\\KeyFlagsCmd" }
func (s *KeyFlagsCmdClass) GetExtend() *string      { return nil }
func (s *KeyFlagsCmdClass) GetImplements() []string { return nil }
func (s *KeyFlagsCmdClass) AsString() string        { return "KeyFlagsCmd{}" }
func (s *KeyFlagsCmdClass) GetSource() any          { return s.source }
func (s *KeyFlagsCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "name":
		return s.name, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "setErr":
		return s.setErr, true
	case "string":
		return s.string, true
	case "err":
		return s.err, true
	case "args":
		return s.args, true
	case "fullName":
		return s.fullName, true
	case "setVal":
		return s.setVal, true
	}
	return nil, false
}

func (s *KeyFlagsCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.result,
		s.setFirstKeyPos,
		s.args,
		s.setErr,
		s.setVal,
		s.val,
		s.name,
		s.string,
		s.err,
		s.fullName,
	}
}

func (s *KeyFlagsCmdClass) GetConstruct() data.Method { return nil }

func (s *KeyFlagsCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *KeyFlagsCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *KeyFlagsCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
