package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewKeyValuesCmdClass() data.ClassStmt {
	return &KeyValuesCmdClass{
		source:         nil,
		setFirstKeyPos: &KeyValuesCmdSetFirstKeyPosMethod{source: nil},
		val:            &KeyValuesCmdValMethod{source: nil},
		fullName:       &KeyValuesCmdFullNameMethod{source: nil},
		setErr:         &KeyValuesCmdSetErrMethod{source: nil},
		setVal:         &KeyValuesCmdSetValMethod{source: nil},
		string:         &KeyValuesCmdStringMethod{source: nil},
		args:           &KeyValuesCmdArgsMethod{source: nil},
		err:            &KeyValuesCmdErrMethod{source: nil},
		name:           &KeyValuesCmdNameMethod{source: nil},
		result:         &KeyValuesCmdResultMethod{source: nil},
	}
}

func NewKeyValuesCmdClassFrom(source *v9src.KeyValuesCmd) data.ClassStmt {
	return &KeyValuesCmdClass{
		source:         source,
		args:           &KeyValuesCmdArgsMethod{source: source},
		err:            &KeyValuesCmdErrMethod{source: source},
		name:           &KeyValuesCmdNameMethod{source: source},
		val:            &KeyValuesCmdValMethod{source: source},
		setErr:         &KeyValuesCmdSetErrMethod{source: source},
		setVal:         &KeyValuesCmdSetValMethod{source: source},
		string:         &KeyValuesCmdStringMethod{source: source},
		fullName:       &KeyValuesCmdFullNameMethod{source: source},
		result:         &KeyValuesCmdResultMethod{source: source},
		setFirstKeyPos: &KeyValuesCmdSetFirstKeyPosMethod{source: source},
	}
}

type KeyValuesCmdClass struct {
	node.Node
	source         *v9src.KeyValuesCmd
	string         data.Method
	fullName       data.Method
	result         data.Method
	setVal         data.Method
	val            data.Method
	name           data.Method
	args           data.Method
	err            data.Method
	setErr         data.Method
	setFirstKeyPos data.Method
}

func (s *KeyValuesCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewKeyValuesCmdClassFrom(&v9src.KeyValuesCmd{}), ctx.CreateBaseContext()), nil
}

func (s *KeyValuesCmdClass) GetName() string         { return "redis\\KeyValuesCmd" }
func (s *KeyValuesCmdClass) GetExtend() *string      { return nil }
func (s *KeyValuesCmdClass) GetImplements() []string { return nil }
func (s *KeyValuesCmdClass) AsString() string        { return "KeyValuesCmd{}" }
func (s *KeyValuesCmdClass) GetSource() any          { return s.source }
func (s *KeyValuesCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "result":
		return s.result, true
	case "string":
		return s.string, true
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	case "setErr":
		return s.setErr, true
	case "setVal":
		return s.setVal, true
	case "name":
		return s.name, true
	}
	return nil, false
}

func (s *KeyValuesCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.result,
		s.setErr,
		s.setFirstKeyPos,
		s.fullName,
		s.setVal,
		s.args,
		s.err,
		s.val,
		s.name,
		s.string,
	}
}

func (s *KeyValuesCmdClass) GetConstruct() data.Method { return nil }

func (s *KeyValuesCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *KeyValuesCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *KeyValuesCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
