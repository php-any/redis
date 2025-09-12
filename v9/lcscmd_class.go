package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewLCSCmdClass() data.ClassStmt {
	return &LCSCmdClass{
		source:         nil,
		name:           &LCSCmdNameMethod{source: nil},
		val:            &LCSCmdValMethod{source: nil},
		setErr:         &LCSCmdSetErrMethod{source: nil},
		args:           &LCSCmdArgsMethod{source: nil},
		err:            &LCSCmdErrMethod{source: nil},
		setFirstKeyPos: &LCSCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &LCSCmdSetValMethod{source: nil},
		string:         &LCSCmdStringMethod{source: nil},
		fullName:       &LCSCmdFullNameMethod{source: nil},
		result:         &LCSCmdResultMethod{source: nil},
	}
}

func NewLCSCmdClassFrom(source *v9src.LCSCmd) data.ClassStmt {
	return &LCSCmdClass{
		source:         source,
		val:            &LCSCmdValMethod{source: source},
		name:           &LCSCmdNameMethod{source: source},
		result:         &LCSCmdResultMethod{source: source},
		setFirstKeyPos: &LCSCmdSetFirstKeyPosMethod{source: source},
		args:           &LCSCmdArgsMethod{source: source},
		err:            &LCSCmdErrMethod{source: source},
		string:         &LCSCmdStringMethod{source: source},
		fullName:       &LCSCmdFullNameMethod{source: source},
		setErr:         &LCSCmdSetErrMethod{source: source},
		setVal:         &LCSCmdSetValMethod{source: source},
	}
}

type LCSCmdClass struct {
	node.Node
	source         *v9src.LCSCmd
	setVal         data.Method
	fullName       data.Method
	string         data.Method
	name           data.Method
	setErr         data.Method
	setFirstKeyPos data.Method
	val            data.Method
	args           data.Method
	result         data.Method
	err            data.Method
}

func (s *LCSCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewLCSCmdClassFrom(&v9src.LCSCmd{}), ctx.CreateBaseContext()), nil
}

func (s *LCSCmdClass) GetName() string         { return "redis\\LCSCmd" }
func (s *LCSCmdClass) GetExtend() *string      { return nil }
func (s *LCSCmdClass) GetImplements() []string { return nil }
func (s *LCSCmdClass) AsString() string        { return "LCSCmd{}" }
func (s *LCSCmdClass) GetSource() any          { return s.source }
func (s *LCSCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "string":
		return s.string, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "setVal":
		return s.setVal, true
	case "setErr":
		return s.setErr, true
	case "args":
		return s.args, true
	}
	return nil, false
}

func (s *LCSCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.args,
		s.err,
		s.result,
		s.setFirstKeyPos,
		s.setVal,
		s.string,
		s.fullName,
		s.setErr,
		s.name,
		s.val,
	}
}

func (s *LCSCmdClass) GetConstruct() data.Method { return nil }

func (s *LCSCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *LCSCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *LCSCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
