package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXStreamSliceCmdClass() data.ClassStmt {
	return &XStreamSliceCmdClass{
		source:         nil,
		val:            &XStreamSliceCmdValMethod{source: nil},
		args:           &XStreamSliceCmdArgsMethod{source: nil},
		fullName:       &XStreamSliceCmdFullNameMethod{source: nil},
		name:           &XStreamSliceCmdNameMethod{source: nil},
		setVal:         &XStreamSliceCmdSetValMethod{source: nil},
		err:            &XStreamSliceCmdErrMethod{source: nil},
		string:         &XStreamSliceCmdStringMethod{source: nil},
		result:         &XStreamSliceCmdResultMethod{source: nil},
		setFirstKeyPos: &XStreamSliceCmdSetFirstKeyPosMethod{source: nil},
		setErr:         &XStreamSliceCmdSetErrMethod{source: nil},
	}
}

func NewXStreamSliceCmdClassFrom(source *v9src.XStreamSliceCmd) data.ClassStmt {
	return &XStreamSliceCmdClass{
		source:         source,
		args:           &XStreamSliceCmdArgsMethod{source: source},
		fullName:       &XStreamSliceCmdFullNameMethod{source: source},
		name:           &XStreamSliceCmdNameMethod{source: source},
		result:         &XStreamSliceCmdResultMethod{source: source},
		string:         &XStreamSliceCmdStringMethod{source: source},
		setErr:         &XStreamSliceCmdSetErrMethod{source: source},
		setFirstKeyPos: &XStreamSliceCmdSetFirstKeyPosMethod{source: source},
		setVal:         &XStreamSliceCmdSetValMethod{source: source},
		err:            &XStreamSliceCmdErrMethod{source: source},
		val:            &XStreamSliceCmdValMethod{source: source},
	}
}

type XStreamSliceCmdClass struct {
	node.Node
	source         *v9src.XStreamSliceCmd
	err            data.Method
	setErr         data.Method
	fullName       data.Method
	name           data.Method
	result         data.Method
	setVal         data.Method
	val            data.Method
	setFirstKeyPos data.Method
	string         data.Method
	args           data.Method
}

func (s *XStreamSliceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXStreamSliceCmdClassFrom(&v9src.XStreamSliceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *XStreamSliceCmdClass) GetName() string         { return "redis\\XStreamSliceCmd" }
func (s *XStreamSliceCmdClass) GetExtend() *string      { return nil }
func (s *XStreamSliceCmdClass) GetImplements() []string { return nil }
func (s *XStreamSliceCmdClass) AsString() string        { return "XStreamSliceCmd{}" }
func (s *XStreamSliceCmdClass) GetSource() any          { return s.source }
func (s *XStreamSliceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "name":
		return s.name, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "fullName":
		return s.fullName, true
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	}
	return nil, false
}

func (s *XStreamSliceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setVal,
		s.args,
		s.name,
		s.setFirstKeyPos,
		s.val,
		s.fullName,
		s.string,
		s.err,
		s.result,
		s.setErr,
	}
}

func (s *XStreamSliceCmdClass) GetConstruct() data.Method { return nil }

func (s *XStreamSliceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *XStreamSliceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *XStreamSliceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
