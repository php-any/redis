package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFloatCmdClass() data.ClassStmt {
	return &FloatCmdClass{
		source:         nil,
		string:         &FloatCmdStringMethod{source: nil},
		args:           &FloatCmdArgsMethod{source: nil},
		err:            &FloatCmdErrMethod{source: nil},
		val:            &FloatCmdValMethod{source: nil},
		setVal:         &FloatCmdSetValMethod{source: nil},
		fullName:       &FloatCmdFullNameMethod{source: nil},
		result:         &FloatCmdResultMethod{source: nil},
		setFirstKeyPos: &FloatCmdSetFirstKeyPosMethod{source: nil},
		name:           &FloatCmdNameMethod{source: nil},
		setErr:         &FloatCmdSetErrMethod{source: nil},
	}
}

func NewFloatCmdClassFrom(source *v9src.FloatCmd) data.ClassStmt {
	return &FloatCmdClass{
		source:         source,
		setFirstKeyPos: &FloatCmdSetFirstKeyPosMethod{source: source},
		val:            &FloatCmdValMethod{source: source},
		args:           &FloatCmdArgsMethod{source: source},
		name:           &FloatCmdNameMethod{source: source},
		fullName:       &FloatCmdFullNameMethod{source: source},
		result:         &FloatCmdResultMethod{source: source},
		setErr:         &FloatCmdSetErrMethod{source: source},
		setVal:         &FloatCmdSetValMethod{source: source},
		string:         &FloatCmdStringMethod{source: source},
		err:            &FloatCmdErrMethod{source: source},
	}
}

type FloatCmdClass struct {
	node.Node
	source         *v9src.FloatCmd
	string         data.Method
	args           data.Method
	setErr         data.Method
	val            data.Method
	fullName       data.Method
	result         data.Method
	setFirstKeyPos data.Method
	name           data.Method
	setVal         data.Method
	err            data.Method
}

func (s *FloatCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFloatCmdClassFrom(&v9src.FloatCmd{}), ctx.CreateBaseContext()), nil
}

func (s *FloatCmdClass) GetName() string         { return "redis\\FloatCmd" }
func (s *FloatCmdClass) GetExtend() *string      { return nil }
func (s *FloatCmdClass) GetImplements() []string { return nil }
func (s *FloatCmdClass) AsString() string        { return "FloatCmd{}" }
func (s *FloatCmdClass) GetSource() any          { return s.source }
func (s *FloatCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "result":
		return s.result, true
	case "args":
		return s.args, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "name":
		return s.name, true
	case "string":
		return s.string, true
	case "fullName":
		return s.fullName, true
	case "setErr":
		return s.setErr, true
	case "setVal":
		return s.setVal, true
	case "val":
		return s.val, true
	case "err":
		return s.err, true
	}
	return nil, false
}

func (s *FloatCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.string,
		s.err,
		s.val,
		s.args,
		s.result,
		s.setFirstKeyPos,
		s.setVal,
		s.fullName,
		s.name,
		s.setErr,
	}
}

func (s *FloatCmdClass) GetConstruct() data.Method { return nil }

func (s *FloatCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *FloatCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *FloatCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
