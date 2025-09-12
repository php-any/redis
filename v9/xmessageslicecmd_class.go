package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXMessageSliceCmdClass() data.ClassStmt {
	return &XMessageSliceCmdClass{
		source:         nil,
		args:           &XMessageSliceCmdArgsMethod{source: nil},
		name:           &XMessageSliceCmdNameMethod{source: nil},
		setErr:         &XMessageSliceCmdSetErrMethod{source: nil},
		val:            &XMessageSliceCmdValMethod{source: nil},
		err:            &XMessageSliceCmdErrMethod{source: nil},
		setVal:         &XMessageSliceCmdSetValMethod{source: nil},
		fullName:       &XMessageSliceCmdFullNameMethod{source: nil},
		result:         &XMessageSliceCmdResultMethod{source: nil},
		setFirstKeyPos: &XMessageSliceCmdSetFirstKeyPosMethod{source: nil},
		string:         &XMessageSliceCmdStringMethod{source: nil},
	}
}

func NewXMessageSliceCmdClassFrom(source *v9src.XMessageSliceCmd) data.ClassStmt {
	return &XMessageSliceCmdClass{
		source:         source,
		val:            &XMessageSliceCmdValMethod{source: source},
		setVal:         &XMessageSliceCmdSetValMethod{source: source},
		err:            &XMessageSliceCmdErrMethod{source: source},
		setFirstKeyPos: &XMessageSliceCmdSetFirstKeyPosMethod{source: source},
		fullName:       &XMessageSliceCmdFullNameMethod{source: source},
		result:         &XMessageSliceCmdResultMethod{source: source},
		args:           &XMessageSliceCmdArgsMethod{source: source},
		name:           &XMessageSliceCmdNameMethod{source: source},
		setErr:         &XMessageSliceCmdSetErrMethod{source: source},
		string:         &XMessageSliceCmdStringMethod{source: source},
	}
}

type XMessageSliceCmdClass struct {
	node.Node
	source         *v9src.XMessageSliceCmd
	err            data.Method
	setFirstKeyPos data.Method
	setVal         data.Method
	fullName       data.Method
	name           data.Method
	setErr         data.Method
	string         data.Method
	args           data.Method
	result         data.Method
	val            data.Method
}

func (s *XMessageSliceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXMessageSliceCmdClassFrom(&v9src.XMessageSliceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *XMessageSliceCmdClass) GetName() string         { return "redis\\XMessageSliceCmd" }
func (s *XMessageSliceCmdClass) GetExtend() *string      { return nil }
func (s *XMessageSliceCmdClass) GetImplements() []string { return nil }
func (s *XMessageSliceCmdClass) AsString() string        { return "XMessageSliceCmd{}" }
func (s *XMessageSliceCmdClass) GetSource() any          { return s.source }
func (s *XMessageSliceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "setVal":
		return s.setVal, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "string":
		return s.string, true
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	}
	return nil, false
}

func (s *XMessageSliceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.string,
		s.name,
		s.args,
		s.err,
		s.result,
		s.setFirstKeyPos,
		s.val,
		s.fullName,
		s.setVal,
		s.setErr,
	}
}

func (s *XMessageSliceCmdClass) GetConstruct() data.Method { return nil }

func (s *XMessageSliceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *XMessageSliceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *XMessageSliceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
