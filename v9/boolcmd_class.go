package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewBoolCmdClass() data.ClassStmt {
	return &BoolCmdClass{
		source:         nil,
		result:         &BoolCmdResultMethod{source: nil},
		setFirstKeyPos: &BoolCmdSetFirstKeyPosMethod{source: nil},
		string:         &BoolCmdStringMethod{source: nil},
		val:            &BoolCmdValMethod{source: nil},
		fullName:       &BoolCmdFullNameMethod{source: nil},
		name:           &BoolCmdNameMethod{source: nil},
		setErr:         &BoolCmdSetErrMethod{source: nil},
		setVal:         &BoolCmdSetValMethod{source: nil},
		args:           &BoolCmdArgsMethod{source: nil},
		err:            &BoolCmdErrMethod{source: nil},
	}
}

func NewBoolCmdClassFrom(source *v9src.BoolCmd) data.ClassStmt {
	return &BoolCmdClass{
		source:         source,
		fullName:       &BoolCmdFullNameMethod{source: source},
		setErr:         &BoolCmdSetErrMethod{source: source},
		string:         &BoolCmdStringMethod{source: source},
		args:           &BoolCmdArgsMethod{source: source},
		result:         &BoolCmdResultMethod{source: source},
		setVal:         &BoolCmdSetValMethod{source: source},
		name:           &BoolCmdNameMethod{source: source},
		setFirstKeyPos: &BoolCmdSetFirstKeyPosMethod{source: source},
		val:            &BoolCmdValMethod{source: source},
		err:            &BoolCmdErrMethod{source: source},
	}
}

type BoolCmdClass struct {
	node.Node
	source         *v9src.BoolCmd
	string         data.Method
	name           data.Method
	setErr         data.Method
	setVal         data.Method
	args           data.Method
	err            data.Method
	fullName       data.Method
	val            data.Method
	result         data.Method
	setFirstKeyPos data.Method
}

func (s *BoolCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewBoolCmdClassFrom(&v9src.BoolCmd{}), ctx.CreateBaseContext()), nil
}

func (s *BoolCmdClass) GetName() string         { return "redis\\BoolCmd" }
func (s *BoolCmdClass) GetExtend() *string      { return nil }
func (s *BoolCmdClass) GetImplements() []string { return nil }
func (s *BoolCmdClass) AsString() string        { return "BoolCmd{}" }
func (s *BoolCmdClass) GetSource() any          { return s.source }
func (s *BoolCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "result":
		return s.result, true
	case "err":
		return s.err, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "string":
		return s.string, true
	case "setErr":
		return s.setErr, true
	case "setVal":
		return s.setVal, true
	case "val":
		return s.val, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "args":
		return s.args, true
	}
	return nil, false
}

func (s *BoolCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setVal,
		s.string,
		s.fullName,
		s.result,
		s.setErr,
		s.setFirstKeyPos,
		s.args,
		s.err,
		s.val,
		s.name,
	}
}

func (s *BoolCmdClass) GetConstruct() data.Method { return nil }

func (s *BoolCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *BoolCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *BoolCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
