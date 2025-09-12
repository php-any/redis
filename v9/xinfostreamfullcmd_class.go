package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXInfoStreamFullCmdClass() data.ClassStmt {
	return &XInfoStreamFullCmdClass{
		source:         nil,
		fullName:       &XInfoStreamFullCmdFullNameMethod{source: nil},
		setErr:         &XInfoStreamFullCmdSetErrMethod{source: nil},
		string:         &XInfoStreamFullCmdStringMethod{source: nil},
		args:           &XInfoStreamFullCmdArgsMethod{source: nil},
		err:            &XInfoStreamFullCmdErrMethod{source: nil},
		name:           &XInfoStreamFullCmdNameMethod{source: nil},
		result:         &XInfoStreamFullCmdResultMethod{source: nil},
		setFirstKeyPos: &XInfoStreamFullCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &XInfoStreamFullCmdSetValMethod{source: nil},
		val:            &XInfoStreamFullCmdValMethod{source: nil},
	}
}

func NewXInfoStreamFullCmdClassFrom(source *v9src.XInfoStreamFullCmd) data.ClassStmt {
	return &XInfoStreamFullCmdClass{
		source:         source,
		fullName:       &XInfoStreamFullCmdFullNameMethod{source: source},
		name:           &XInfoStreamFullCmdNameMethod{source: source},
		setVal:         &XInfoStreamFullCmdSetValMethod{source: source},
		string:         &XInfoStreamFullCmdStringMethod{source: source},
		val:            &XInfoStreamFullCmdValMethod{source: source},
		args:           &XInfoStreamFullCmdArgsMethod{source: source},
		err:            &XInfoStreamFullCmdErrMethod{source: source},
		result:         &XInfoStreamFullCmdResultMethod{source: source},
		setErr:         &XInfoStreamFullCmdSetErrMethod{source: source},
		setFirstKeyPos: &XInfoStreamFullCmdSetFirstKeyPosMethod{source: source},
	}
}

type XInfoStreamFullCmdClass struct {
	node.Node
	source         *v9src.XInfoStreamFullCmd
	val            data.Method
	args           data.Method
	err            data.Method
	setErr         data.Method
	setFirstKeyPos data.Method
	fullName       data.Method
	result         data.Method
	setVal         data.Method
	string         data.Method
	name           data.Method
}

func (s *XInfoStreamFullCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXInfoStreamFullCmdClassFrom(&v9src.XInfoStreamFullCmd{}), ctx.CreateBaseContext()), nil
}

func (s *XInfoStreamFullCmdClass) GetName() string         { return "redis\\XInfoStreamFullCmd" }
func (s *XInfoStreamFullCmdClass) GetExtend() *string      { return nil }
func (s *XInfoStreamFullCmdClass) GetImplements() []string { return nil }
func (s *XInfoStreamFullCmdClass) AsString() string        { return "XInfoStreamFullCmd{}" }
func (s *XInfoStreamFullCmdClass) GetSource() any          { return s.source }
func (s *XInfoStreamFullCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "err":
		return s.err, true
	case "setErr":
		return s.setErr, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "setVal":
		return s.setVal, true
	case "val":
		return s.val, true
	case "string":
		return s.string, true
	case "args":
		return s.args, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "result":
		return s.result, true
	}
	return nil, false
}

func (s *XInfoStreamFullCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setFirstKeyPos,
		s.result,
		s.setErr,
		s.setVal,
		s.string,
		s.args,
		s.err,
		s.fullName,
		s.val,
		s.name,
	}
}

func (s *XInfoStreamFullCmdClass) GetConstruct() data.Method { return nil }

func (s *XInfoStreamFullCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *XInfoStreamFullCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *XInfoStreamFullCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
