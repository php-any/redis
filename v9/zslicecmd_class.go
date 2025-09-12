package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewZSliceCmdClass() data.ClassStmt {
	return &ZSliceCmdClass{
		source:         nil,
		result:         &ZSliceCmdResultMethod{source: nil},
		name:           &ZSliceCmdNameMethod{source: nil},
		setErr:         &ZSliceCmdSetErrMethod{source: nil},
		err:            &ZSliceCmdErrMethod{source: nil},
		fullName:       &ZSliceCmdFullNameMethod{source: nil},
		setFirstKeyPos: &ZSliceCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &ZSliceCmdSetValMethod{source: nil},
		string:         &ZSliceCmdStringMethod{source: nil},
		val:            &ZSliceCmdValMethod{source: nil},
		args:           &ZSliceCmdArgsMethod{source: nil},
	}
}

func NewZSliceCmdClassFrom(source *v9src.ZSliceCmd) data.ClassStmt {
	return &ZSliceCmdClass{
		source:         source,
		setVal:         &ZSliceCmdSetValMethod{source: source},
		name:           &ZSliceCmdNameMethod{source: source},
		setErr:         &ZSliceCmdSetErrMethod{source: source},
		string:         &ZSliceCmdStringMethod{source: source},
		fullName:       &ZSliceCmdFullNameMethod{source: source},
		args:           &ZSliceCmdArgsMethod{source: source},
		err:            &ZSliceCmdErrMethod{source: source},
		result:         &ZSliceCmdResultMethod{source: source},
		setFirstKeyPos: &ZSliceCmdSetFirstKeyPosMethod{source: source},
		val:            &ZSliceCmdValMethod{source: source},
	}
}

type ZSliceCmdClass struct {
	node.Node
	source         *v9src.ZSliceCmd
	setVal         data.Method
	err            data.Method
	setErr         data.Method
	setFirstKeyPos data.Method
	val            data.Method
	args           data.Method
	name           data.Method
	result         data.Method
	string         data.Method
	fullName       data.Method
}

func (s *ZSliceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewZSliceCmdClassFrom(&v9src.ZSliceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *ZSliceCmdClass) GetName() string         { return "redis\\ZSliceCmd" }
func (s *ZSliceCmdClass) GetExtend() *string      { return nil }
func (s *ZSliceCmdClass) GetImplements() []string { return nil }
func (s *ZSliceCmdClass) AsString() string        { return "ZSliceCmd{}" }
func (s *ZSliceCmdClass) GetSource() any          { return s.source }
func (s *ZSliceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "setVal":
		return s.setVal, true
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	case "setErr":
		return s.setErr, true
	case "string":
		return s.string, true
	}
	return nil, false
}

func (s *ZSliceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.args,
		s.name,
		s.setVal,
		s.string,
		s.val,
		s.err,
		s.fullName,
		s.result,
		s.setErr,
		s.setFirstKeyPos,
	}
}

func (s *ZSliceCmdClass) GetConstruct() data.Method { return nil }

func (s *ZSliceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *ZSliceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *ZSliceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
