package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTDigestInfoCmdClass() data.ClassStmt {
	return &TDigestInfoCmdClass{
		source:         nil,
		result:         &TDigestInfoCmdResultMethod{source: nil},
		setErr:         &TDigestInfoCmdSetErrMethod{source: nil},
		val:            &TDigestInfoCmdValMethod{source: nil},
		err:            &TDigestInfoCmdErrMethod{source: nil},
		setFirstKeyPos: &TDigestInfoCmdSetFirstKeyPosMethod{source: nil},
		name:           &TDigestInfoCmdNameMethod{source: nil},
		setVal:         &TDigestInfoCmdSetValMethod{source: nil},
		string:         &TDigestInfoCmdStringMethod{source: nil},
		args:           &TDigestInfoCmdArgsMethod{source: nil},
		fullName:       &TDigestInfoCmdFullNameMethod{source: nil},
	}
}

func NewTDigestInfoCmdClassFrom(source *v9src.TDigestInfoCmd) data.ClassStmt {
	return &TDigestInfoCmdClass{
		source:         source,
		string:         &TDigestInfoCmdStringMethod{source: source},
		args:           &TDigestInfoCmdArgsMethod{source: source},
		setVal:         &TDigestInfoCmdSetValMethod{source: source},
		val:            &TDigestInfoCmdValMethod{source: source},
		name:           &TDigestInfoCmdNameMethod{source: source},
		fullName:       &TDigestInfoCmdFullNameMethod{source: source},
		setErr:         &TDigestInfoCmdSetErrMethod{source: source},
		err:            &TDigestInfoCmdErrMethod{source: source},
		result:         &TDigestInfoCmdResultMethod{source: source},
		setFirstKeyPos: &TDigestInfoCmdSetFirstKeyPosMethod{source: source},
	}
}

type TDigestInfoCmdClass struct {
	node.Node
	source         *v9src.TDigestInfoCmd
	args           data.Method
	err            data.Method
	setErr         data.Method
	string         data.Method
	val            data.Method
	name           data.Method
	fullName       data.Method
	result         data.Method
	setVal         data.Method
	setFirstKeyPos data.Method
}

func (s *TDigestInfoCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTDigestInfoCmdClassFrom(&v9src.TDigestInfoCmd{}), ctx.CreateBaseContext()), nil
}

func (s *TDigestInfoCmdClass) GetName() string         { return "redis\\TDigestInfoCmd" }
func (s *TDigestInfoCmdClass) GetExtend() *string      { return nil }
func (s *TDigestInfoCmdClass) GetImplements() []string { return nil }
func (s *TDigestInfoCmdClass) AsString() string        { return "TDigestInfoCmd{}" }
func (s *TDigestInfoCmdClass) GetSource() any          { return s.source }
func (s *TDigestInfoCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "name":
		return s.name, true
	case "result":
		return s.result, true
	case "string":
		return s.string, true
	case "setErr":
		return s.setErr, true
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "fullName":
		return s.fullName, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "setVal":
		return s.setVal, true
	case "err":
		return s.err, true
	}
	return nil, false
}

func (s *TDigestInfoCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.fullName,
		s.name,
		s.result,
		s.setVal,
		s.string,
		s.args,
		s.setErr,
		s.val,
		s.setFirstKeyPos,
		s.err,
	}
}

func (s *TDigestInfoCmdClass) GetConstruct() data.Method { return nil }

func (s *TDigestInfoCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *TDigestInfoCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *TDigestInfoCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
