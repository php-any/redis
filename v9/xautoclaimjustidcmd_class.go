package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXAutoClaimJustIDCmdClass() data.ClassStmt {
	return &XAutoClaimJustIDCmdClass{
		source:         nil,
		setVal:         &XAutoClaimJustIDCmdSetValMethod{source: nil},
		err:            &XAutoClaimJustIDCmdErrMethod{source: nil},
		setFirstKeyPos: &XAutoClaimJustIDCmdSetFirstKeyPosMethod{source: nil},
		string:         &XAutoClaimJustIDCmdStringMethod{source: nil},
		val:            &XAutoClaimJustIDCmdValMethod{source: nil},
		args:           &XAutoClaimJustIDCmdArgsMethod{source: nil},
		setErr:         &XAutoClaimJustIDCmdSetErrMethod{source: nil},
		fullName:       &XAutoClaimJustIDCmdFullNameMethod{source: nil},
		name:           &XAutoClaimJustIDCmdNameMethod{source: nil},
		result:         &XAutoClaimJustIDCmdResultMethod{source: nil},
	}
}

func NewXAutoClaimJustIDCmdClassFrom(source *v9src.XAutoClaimJustIDCmd) data.ClassStmt {
	return &XAutoClaimJustIDCmdClass{
		source:         source,
		string:         &XAutoClaimJustIDCmdStringMethod{source: source},
		result:         &XAutoClaimJustIDCmdResultMethod{source: source},
		setVal:         &XAutoClaimJustIDCmdSetValMethod{source: source},
		val:            &XAutoClaimJustIDCmdValMethod{source: source},
		name:           &XAutoClaimJustIDCmdNameMethod{source: source},
		err:            &XAutoClaimJustIDCmdErrMethod{source: source},
		fullName:       &XAutoClaimJustIDCmdFullNameMethod{source: source},
		setFirstKeyPos: &XAutoClaimJustIDCmdSetFirstKeyPosMethod{source: source},
		args:           &XAutoClaimJustIDCmdArgsMethod{source: source},
		setErr:         &XAutoClaimJustIDCmdSetErrMethod{source: source},
	}
}

type XAutoClaimJustIDCmdClass struct {
	node.Node
	source         *v9src.XAutoClaimJustIDCmd
	name           data.Method
	string         data.Method
	err            data.Method
	fullName       data.Method
	result         data.Method
	setErr         data.Method
	setVal         data.Method
	args           data.Method
	setFirstKeyPos data.Method
	val            data.Method
}

func (s *XAutoClaimJustIDCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXAutoClaimJustIDCmdClassFrom(&v9src.XAutoClaimJustIDCmd{}), ctx.CreateBaseContext()), nil
}

func (s *XAutoClaimJustIDCmdClass) GetName() string         { return "redis\\XAutoClaimJustIDCmd" }
func (s *XAutoClaimJustIDCmdClass) GetExtend() *string      { return nil }
func (s *XAutoClaimJustIDCmdClass) GetImplements() []string { return nil }
func (s *XAutoClaimJustIDCmdClass) AsString() string        { return "XAutoClaimJustIDCmd{}" }
func (s *XAutoClaimJustIDCmdClass) GetSource() any          { return s.source }
func (s *XAutoClaimJustIDCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "setVal":
		return s.setVal, true
	case "val":
		return s.val, true
	case "fullName":
		return s.fullName, true
	case "setErr":
		return s.setErr, true
	case "string":
		return s.string, true
	case "args":
		return s.args, true
	case "result":
		return s.result, true
	case "err":
		return s.err, true
	case "name":
		return s.name, true
	}
	return nil, false
}

func (s *XAutoClaimJustIDCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.args,
		s.fullName,
		s.result,
		s.val,
		s.err,
		s.name,
		s.setErr,
		s.setFirstKeyPos,
		s.setVal,
		s.string,
	}
}

func (s *XAutoClaimJustIDCmdClass) GetConstruct() data.Method { return nil }

func (s *XAutoClaimJustIDCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *XAutoClaimJustIDCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *XAutoClaimJustIDCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
