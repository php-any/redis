package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXAutoClaimCmdClass() data.ClassStmt {
	return &XAutoClaimCmdClass{
		source:         nil,
		string:         &XAutoClaimCmdStringMethod{source: nil},
		result:         &XAutoClaimCmdResultMethod{source: nil},
		setErr:         &XAutoClaimCmdSetErrMethod{source: nil},
		fullName:       &XAutoClaimCmdFullNameMethod{source: nil},
		val:            &XAutoClaimCmdValMethod{source: nil},
		err:            &XAutoClaimCmdErrMethod{source: nil},
		name:           &XAutoClaimCmdNameMethod{source: nil},
		setVal:         &XAutoClaimCmdSetValMethod{source: nil},
		args:           &XAutoClaimCmdArgsMethod{source: nil},
		setFirstKeyPos: &XAutoClaimCmdSetFirstKeyPosMethod{source: nil},
	}
}

func NewXAutoClaimCmdClassFrom(source *v9src.XAutoClaimCmd) data.ClassStmt {
	return &XAutoClaimCmdClass{
		source:         source,
		string:         &XAutoClaimCmdStringMethod{source: source},
		args:           &XAutoClaimCmdArgsMethod{source: source},
		fullName:       &XAutoClaimCmdFullNameMethod{source: source},
		setFirstKeyPos: &XAutoClaimCmdSetFirstKeyPosMethod{source: source},
		result:         &XAutoClaimCmdResultMethod{source: source},
		setVal:         &XAutoClaimCmdSetValMethod{source: source},
		err:            &XAutoClaimCmdErrMethod{source: source},
		name:           &XAutoClaimCmdNameMethod{source: source},
		setErr:         &XAutoClaimCmdSetErrMethod{source: source},
		val:            &XAutoClaimCmdValMethod{source: source},
	}
}

type XAutoClaimCmdClass struct {
	node.Node
	source         *v9src.XAutoClaimCmd
	setVal         data.Method
	string         data.Method
	args           data.Method
	result         data.Method
	setFirstKeyPos data.Method
	err            data.Method
	val            data.Method
	fullName       data.Method
	name           data.Method
	setErr         data.Method
}

func (s *XAutoClaimCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXAutoClaimCmdClassFrom(&v9src.XAutoClaimCmd{}), ctx.CreateBaseContext()), nil
}

func (s *XAutoClaimCmdClass) GetName() string         { return "redis\\XAutoClaimCmd" }
func (s *XAutoClaimCmdClass) GetExtend() *string      { return nil }
func (s *XAutoClaimCmdClass) GetImplements() []string { return nil }
func (s *XAutoClaimCmdClass) AsString() string        { return "XAutoClaimCmd{}" }
func (s *XAutoClaimCmdClass) GetSource() any          { return s.source }
func (s *XAutoClaimCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "result":
		return s.result, true
	case "setVal":
		return s.setVal, true
	case "setErr":
		return s.setErr, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "string":
		return s.string, true
	}
	return nil, false
}

func (s *XAutoClaimCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.val,
		s.args,
		s.result,
		s.setErr,
		s.setFirstKeyPos,
		s.err,
		s.name,
		s.string,
		s.fullName,
		s.setVal,
	}
}

func (s *XAutoClaimCmdClass) GetConstruct() data.Method { return nil }

func (s *XAutoClaimCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *XAutoClaimCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *XAutoClaimCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
