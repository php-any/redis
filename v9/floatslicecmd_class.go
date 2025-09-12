package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFloatSliceCmdClass() data.ClassStmt {
	return &FloatSliceCmdClass{
		source:         nil,
		fullName:       &FloatSliceCmdFullNameMethod{source: nil},
		name:           &FloatSliceCmdNameMethod{source: nil},
		val:            &FloatSliceCmdValMethod{source: nil},
		result:         &FloatSliceCmdResultMethod{source: nil},
		setErr:         &FloatSliceCmdSetErrMethod{source: nil},
		setVal:         &FloatSliceCmdSetValMethod{source: nil},
		string:         &FloatSliceCmdStringMethod{source: nil},
		args:           &FloatSliceCmdArgsMethod{source: nil},
		err:            &FloatSliceCmdErrMethod{source: nil},
		setFirstKeyPos: &FloatSliceCmdSetFirstKeyPosMethod{source: nil},
	}
}

func NewFloatSliceCmdClassFrom(source *v9src.FloatSliceCmd) data.ClassStmt {
	return &FloatSliceCmdClass{
		source:         source,
		string:         &FloatSliceCmdStringMethod{source: source},
		val:            &FloatSliceCmdValMethod{source: source},
		setVal:         &FloatSliceCmdSetValMethod{source: source},
		result:         &FloatSliceCmdResultMethod{source: source},
		setFirstKeyPos: &FloatSliceCmdSetFirstKeyPosMethod{source: source},
		err:            &FloatSliceCmdErrMethod{source: source},
		fullName:       &FloatSliceCmdFullNameMethod{source: source},
		setErr:         &FloatSliceCmdSetErrMethod{source: source},
		args:           &FloatSliceCmdArgsMethod{source: source},
		name:           &FloatSliceCmdNameMethod{source: source},
	}
}

type FloatSliceCmdClass struct {
	node.Node
	source         *v9src.FloatSliceCmd
	string         data.Method
	val            data.Method
	name           data.Method
	setVal         data.Method
	fullName       data.Method
	result         data.Method
	setFirstKeyPos data.Method
	args           data.Method
	err            data.Method
	setErr         data.Method
}

func (s *FloatSliceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFloatSliceCmdClassFrom(&v9src.FloatSliceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *FloatSliceCmdClass) GetName() string         { return "redis\\FloatSliceCmd" }
func (s *FloatSliceCmdClass) GetExtend() *string      { return nil }
func (s *FloatSliceCmdClass) GetImplements() []string { return nil }
func (s *FloatSliceCmdClass) AsString() string        { return "FloatSliceCmd{}" }
func (s *FloatSliceCmdClass) GetSource() any          { return s.source }
func (s *FloatSliceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "args":
		return s.args, true
	case "name":
		return s.name, true
	case "val":
		return s.val, true
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	case "setErr":
		return s.setErr, true
	}
	return nil, false
}

func (s *FloatSliceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.err,
		s.name,
		s.result,
		s.setErr,
		s.setVal,
		s.string,
		s.args,
		s.fullName,
		s.setFirstKeyPos,
		s.val,
	}
}

func (s *FloatSliceCmdClass) GetConstruct() data.Method { return nil }

func (s *FloatSliceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *FloatSliceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *FloatSliceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
