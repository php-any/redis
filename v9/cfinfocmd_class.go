package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewCFInfoCmdClass() data.ClassStmt {
	return &CFInfoCmdClass{
		source:         nil,
		args:           &CFInfoCmdArgsMethod{source: nil},
		err:            &CFInfoCmdErrMethod{source: nil},
		setFirstKeyPos: &CFInfoCmdSetFirstKeyPosMethod{source: nil},
		string:         &CFInfoCmdStringMethod{source: nil},
		setErr:         &CFInfoCmdSetErrMethod{source: nil},
		setVal:         &CFInfoCmdSetValMethod{source: nil},
		fullName:       &CFInfoCmdFullNameMethod{source: nil},
		name:           &CFInfoCmdNameMethod{source: nil},
		result:         &CFInfoCmdResultMethod{source: nil},
		val:            &CFInfoCmdValMethod{source: nil},
	}
}

func NewCFInfoCmdClassFrom(source *v9src.CFInfoCmd) data.ClassStmt {
	return &CFInfoCmdClass{
		source:         source,
		err:            &CFInfoCmdErrMethod{source: source},
		string:         &CFInfoCmdStringMethod{source: source},
		args:           &CFInfoCmdArgsMethod{source: source},
		setErr:         &CFInfoCmdSetErrMethod{source: source},
		setVal:         &CFInfoCmdSetValMethod{source: source},
		fullName:       &CFInfoCmdFullNameMethod{source: source},
		result:         &CFInfoCmdResultMethod{source: source},
		val:            &CFInfoCmdValMethod{source: source},
		name:           &CFInfoCmdNameMethod{source: source},
		setFirstKeyPos: &CFInfoCmdSetFirstKeyPosMethod{source: source},
	}
}

type CFInfoCmdClass struct {
	node.Node
	source         *v9src.CFInfoCmd
	err            data.Method
	fullName       data.Method
	name           data.Method
	setErr         data.Method
	setFirstKeyPos data.Method
	result         data.Method
	setVal         data.Method
	string         data.Method
	val            data.Method
	args           data.Method
}

func (s *CFInfoCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewCFInfoCmdClassFrom(&v9src.CFInfoCmd{}), ctx.CreateBaseContext()), nil
}

func (s *CFInfoCmdClass) GetName() string         { return "redis\\CFInfoCmd" }
func (s *CFInfoCmdClass) GetExtend() *string      { return nil }
func (s *CFInfoCmdClass) GetImplements() []string { return nil }
func (s *CFInfoCmdClass) AsString() string        { return "CFInfoCmd{}" }
func (s *CFInfoCmdClass) GetSource() any          { return s.source }
func (s *CFInfoCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setVal":
		return s.setVal, true
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	case "result":
		return s.result, true
	case "fullName":
		return s.fullName, true
	case "string":
		return s.string, true
	case "name":
		return s.name, true
	case "setErr":
		return s.setErr, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	}
	return nil, false
}

func (s *CFInfoCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.args,
		s.fullName,
		s.result,
		s.setFirstKeyPos,
		s.name,
		s.setErr,
		s.setVal,
		s.string,
		s.val,
		s.err,
	}
}

func (s *CFInfoCmdClass) GetConstruct() data.Method { return nil }

func (s *CFInfoCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *CFInfoCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *CFInfoCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
