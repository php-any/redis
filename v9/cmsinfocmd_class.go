package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewCMSInfoCmdClass() data.ClassStmt {
	return &CMSInfoCmdClass{
		source:         nil,
		args:           &CMSInfoCmdArgsMethod{source: nil},
		setFirstKeyPos: &CMSInfoCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &CMSInfoCmdSetValMethod{source: nil},
		val:            &CMSInfoCmdValMethod{source: nil},
		err:            &CMSInfoCmdErrMethod{source: nil},
		name:           &CMSInfoCmdNameMethod{source: nil},
		string:         &CMSInfoCmdStringMethod{source: nil},
		fullName:       &CMSInfoCmdFullNameMethod{source: nil},
		result:         &CMSInfoCmdResultMethod{source: nil},
		setErr:         &CMSInfoCmdSetErrMethod{source: nil},
	}
}

func NewCMSInfoCmdClassFrom(source *v9src.CMSInfoCmd) data.ClassStmt {
	return &CMSInfoCmdClass{
		source:         source,
		name:           &CMSInfoCmdNameMethod{source: source},
		result:         &CMSInfoCmdResultMethod{source: source},
		setFirstKeyPos: &CMSInfoCmdSetFirstKeyPosMethod{source: source},
		setVal:         &CMSInfoCmdSetValMethod{source: source},
		val:            &CMSInfoCmdValMethod{source: source},
		fullName:       &CMSInfoCmdFullNameMethod{source: source},
		setErr:         &CMSInfoCmdSetErrMethod{source: source},
		err:            &CMSInfoCmdErrMethod{source: source},
		string:         &CMSInfoCmdStringMethod{source: source},
		args:           &CMSInfoCmdArgsMethod{source: source},
	}
}

type CMSInfoCmdClass struct {
	node.Node
	source         *v9src.CMSInfoCmd
	val            data.Method
	setVal         data.Method
	name           data.Method
	args           data.Method
	err            data.Method
	result         data.Method
	fullName       data.Method
	setErr         data.Method
	setFirstKeyPos data.Method
	string         data.Method
}

func (s *CMSInfoCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewCMSInfoCmdClassFrom(&v9src.CMSInfoCmd{}), ctx.CreateBaseContext()), nil
}

func (s *CMSInfoCmdClass) GetName() string         { return "redis\\CMSInfoCmd" }
func (s *CMSInfoCmdClass) GetExtend() *string      { return nil }
func (s *CMSInfoCmdClass) GetImplements() []string { return nil }
func (s *CMSInfoCmdClass) AsString() string        { return "CMSInfoCmd{}" }
func (s *CMSInfoCmdClass) GetSource() any          { return s.source }
func (s *CMSInfoCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "string":
		return s.string, true
	case "val":
		return s.val, true
	case "fullName":
		return s.fullName, true
	case "err":
		return s.err, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "name":
		return s.name, true
	case "setErr":
		return s.setErr, true
	case "args":
		return s.args, true
	case "result":
		return s.result, true
	case "setVal":
		return s.setVal, true
	}
	return nil, false
}

func (s *CMSInfoCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.name,
		s.setFirstKeyPos,
		s.result,
		s.setVal,
		s.string,
		s.setErr,
		s.err,
		s.val,
		s.args,
		s.fullName,
	}
}

func (s *CMSInfoCmdClass) GetConstruct() data.Method { return nil }

func (s *CMSInfoCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *CMSInfoCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *CMSInfoCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
