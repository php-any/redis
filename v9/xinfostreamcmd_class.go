package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXInfoStreamCmdClass() data.ClassStmt {
	return &XInfoStreamCmdClass{
		source:         nil,
		args:           &XInfoStreamCmdArgsMethod{source: nil},
		result:         &XInfoStreamCmdResultMethod{source: nil},
		setFirstKeyPos: &XInfoStreamCmdSetFirstKeyPosMethod{source: nil},
		err:            &XInfoStreamCmdErrMethod{source: nil},
		fullName:       &XInfoStreamCmdFullNameMethod{source: nil},
		name:           &XInfoStreamCmdNameMethod{source: nil},
		setErr:         &XInfoStreamCmdSetErrMethod{source: nil},
		setVal:         &XInfoStreamCmdSetValMethod{source: nil},
		string:         &XInfoStreamCmdStringMethod{source: nil},
		val:            &XInfoStreamCmdValMethod{source: nil},
	}
}

func NewXInfoStreamCmdClassFrom(source *v9src.XInfoStreamCmd) data.ClassStmt {
	return &XInfoStreamCmdClass{
		source:         source,
		setErr:         &XInfoStreamCmdSetErrMethod{source: source},
		setFirstKeyPos: &XInfoStreamCmdSetFirstKeyPosMethod{source: source},
		setVal:         &XInfoStreamCmdSetValMethod{source: source},
		args:           &XInfoStreamCmdArgsMethod{source: source},
		string:         &XInfoStreamCmdStringMethod{source: source},
		val:            &XInfoStreamCmdValMethod{source: source},
		err:            &XInfoStreamCmdErrMethod{source: source},
		fullName:       &XInfoStreamCmdFullNameMethod{source: source},
		name:           &XInfoStreamCmdNameMethod{source: source},
		result:         &XInfoStreamCmdResultMethod{source: source},
	}
}

type XInfoStreamCmdClass struct {
	node.Node
	source         *v9src.XInfoStreamCmd
	val            data.Method
	args           data.Method
	name           data.Method
	setErr         data.Method
	setVal         data.Method
	string         data.Method
	setFirstKeyPos data.Method
	err            data.Method
	fullName       data.Method
	result         data.Method
}

func (s *XInfoStreamCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXInfoStreamCmdClassFrom(&v9src.XInfoStreamCmd{}), ctx.CreateBaseContext()), nil
}

func (s *XInfoStreamCmdClass) GetName() string         { return "redis\\XInfoStreamCmd" }
func (s *XInfoStreamCmdClass) GetExtend() *string      { return nil }
func (s *XInfoStreamCmdClass) GetImplements() []string { return nil }
func (s *XInfoStreamCmdClass) AsString() string        { return "XInfoStreamCmd{}" }
func (s *XInfoStreamCmdClass) GetSource() any          { return s.source }
func (s *XInfoStreamCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	case "setErr":
		return s.setErr, true
	case "args":
		return s.args, true
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	case "name":
		return s.name, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	}
	return nil, false
}

func (s *XInfoStreamCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setErr,
		s.setFirstKeyPos,
		s.val,
		s.err,
		s.setVal,
		s.string,
		s.args,
		s.fullName,
		s.name,
		s.result,
	}
}

func (s *XInfoStreamCmdClass) GetConstruct() data.Method { return nil }

func (s *XInfoStreamCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *XInfoStreamCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *XInfoStreamCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
