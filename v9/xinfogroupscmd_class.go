package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXInfoGroupsCmdClass() data.ClassStmt {
	return &XInfoGroupsCmdClass{
		source:         nil,
		string:         &XInfoGroupsCmdStringMethod{source: nil},
		val:            &XInfoGroupsCmdValMethod{source: nil},
		fullName:       &XInfoGroupsCmdFullNameMethod{source: nil},
		name:           &XInfoGroupsCmdNameMethod{source: nil},
		setErr:         &XInfoGroupsCmdSetErrMethod{source: nil},
		result:         &XInfoGroupsCmdResultMethod{source: nil},
		setFirstKeyPos: &XInfoGroupsCmdSetFirstKeyPosMethod{source: nil},
		args:           &XInfoGroupsCmdArgsMethod{source: nil},
		err:            &XInfoGroupsCmdErrMethod{source: nil},
		setVal:         &XInfoGroupsCmdSetValMethod{source: nil},
	}
}

func NewXInfoGroupsCmdClassFrom(source *v9src.XInfoGroupsCmd) data.ClassStmt {
	return &XInfoGroupsCmdClass{
		source:         source,
		name:           &XInfoGroupsCmdNameMethod{source: source},
		result:         &XInfoGroupsCmdResultMethod{source: source},
		setErr:         &XInfoGroupsCmdSetErrMethod{source: source},
		setFirstKeyPos: &XInfoGroupsCmdSetFirstKeyPosMethod{source: source},
		string:         &XInfoGroupsCmdStringMethod{source: source},
		fullName:       &XInfoGroupsCmdFullNameMethod{source: source},
		setVal:         &XInfoGroupsCmdSetValMethod{source: source},
		err:            &XInfoGroupsCmdErrMethod{source: source},
		args:           &XInfoGroupsCmdArgsMethod{source: source},
		val:            &XInfoGroupsCmdValMethod{source: source},
	}
}

type XInfoGroupsCmdClass struct {
	node.Node
	source         *v9src.XInfoGroupsCmd
	args           data.Method
	err            data.Method
	fullName       data.Method
	name           data.Method
	setVal         data.Method
	string         data.Method
	result         data.Method
	setFirstKeyPos data.Method
	val            data.Method
	setErr         data.Method
}

func (s *XInfoGroupsCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXInfoGroupsCmdClassFrom(&v9src.XInfoGroupsCmd{}), ctx.CreateBaseContext()), nil
}

func (s *XInfoGroupsCmdClass) GetName() string         { return "redis\\XInfoGroupsCmd" }
func (s *XInfoGroupsCmdClass) GetExtend() *string      { return nil }
func (s *XInfoGroupsCmdClass) GetImplements() []string { return nil }
func (s *XInfoGroupsCmdClass) AsString() string        { return "XInfoGroupsCmd{}" }
func (s *XInfoGroupsCmdClass) GetSource() any          { return s.source }
func (s *XInfoGroupsCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setVal":
		return s.setVal, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "string":
		return s.string, true
	case "val":
		return s.val, true
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	}
	return nil, false
}

func (s *XInfoGroupsCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.name,
		s.setVal,
		s.setErr,
		s.string,
		s.val,
		s.setFirstKeyPos,
		s.args,
		s.err,
		s.fullName,
		s.result,
	}
}

func (s *XInfoGroupsCmdClass) GetConstruct() data.Method { return nil }

func (s *XInfoGroupsCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *XInfoGroupsCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *XInfoGroupsCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
