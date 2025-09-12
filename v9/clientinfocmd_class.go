package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewClientInfoCmdClass() data.ClassStmt {
	return &ClientInfoCmdClass{
		source:         nil,
		name:           &ClientInfoCmdNameMethod{source: nil},
		setFirstKeyPos: &ClientInfoCmdSetFirstKeyPosMethod{source: nil},
		string:         &ClientInfoCmdStringMethod{source: nil},
		setVal:         &ClientInfoCmdSetValMethod{source: nil},
		args:           &ClientInfoCmdArgsMethod{source: nil},
		fullName:       &ClientInfoCmdFullNameMethod{source: nil},
		result:         &ClientInfoCmdResultMethod{source: nil},
		setErr:         &ClientInfoCmdSetErrMethod{source: nil},
		val:            &ClientInfoCmdValMethod{source: nil},
		err:            &ClientInfoCmdErrMethod{source: nil},
	}
}

func NewClientInfoCmdClassFrom(source *v9src.ClientInfoCmd) data.ClassStmt {
	return &ClientInfoCmdClass{
		source:         source,
		err:            &ClientInfoCmdErrMethod{source: source},
		fullName:       &ClientInfoCmdFullNameMethod{source: source},
		name:           &ClientInfoCmdNameMethod{source: source},
		setErr:         &ClientInfoCmdSetErrMethod{source: source},
		string:         &ClientInfoCmdStringMethod{source: source},
		setFirstKeyPos: &ClientInfoCmdSetFirstKeyPosMethod{source: source},
		val:            &ClientInfoCmdValMethod{source: source},
		args:           &ClientInfoCmdArgsMethod{source: source},
		setVal:         &ClientInfoCmdSetValMethod{source: source},
		result:         &ClientInfoCmdResultMethod{source: source},
	}
}

type ClientInfoCmdClass struct {
	node.Node
	source         *v9src.ClientInfoCmd
	result         data.Method
	string         data.Method
	val            data.Method
	fullName       data.Method
	name           data.Method
	setErr         data.Method
	args           data.Method
	err            data.Method
	setFirstKeyPos data.Method
	setVal         data.Method
}

func (s *ClientInfoCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewClientInfoCmdClassFrom(&v9src.ClientInfoCmd{}), ctx.CreateBaseContext()), nil
}

func (s *ClientInfoCmdClass) GetName() string         { return "redis\\ClientInfoCmd" }
func (s *ClientInfoCmdClass) GetExtend() *string      { return nil }
func (s *ClientInfoCmdClass) GetImplements() []string { return nil }
func (s *ClientInfoCmdClass) AsString() string        { return "ClientInfoCmd{}" }
func (s *ClientInfoCmdClass) GetSource() any          { return s.source }
func (s *ClientInfoCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setVal":
		return s.setVal, true
	case "val":
		return s.val, true
	case "fullName":
		return s.fullName, true
	case "result":
		return s.result, true
	case "args":
		return s.args, true
	case "string":
		return s.string, true
	case "name":
		return s.name, true
	case "setErr":
		return s.setErr, true
	case "err":
		return s.err, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	}
	return nil, false
}

func (s *ClientInfoCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.err,
		s.result,
		s.setFirstKeyPos,
		s.setVal,
		s.string,
		s.args,
		s.fullName,
		s.val,
		s.name,
		s.setErr,
	}
}

func (s *ClientInfoCmdClass) GetConstruct() data.Method { return nil }

func (s *ClientInfoCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *ClientInfoCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *ClientInfoCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
