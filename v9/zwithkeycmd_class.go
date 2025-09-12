package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewZWithKeyCmdClass() data.ClassStmt {
	return &ZWithKeyCmdClass{
		source:         nil,
		fullName:       &ZWithKeyCmdFullNameMethod{source: nil},
		setFirstKeyPos: &ZWithKeyCmdSetFirstKeyPosMethod{source: nil},
		val:            &ZWithKeyCmdValMethod{source: nil},
		name:           &ZWithKeyCmdNameMethod{source: nil},
		result:         &ZWithKeyCmdResultMethod{source: nil},
		setErr:         &ZWithKeyCmdSetErrMethod{source: nil},
		setVal:         &ZWithKeyCmdSetValMethod{source: nil},
		string:         &ZWithKeyCmdStringMethod{source: nil},
		args:           &ZWithKeyCmdArgsMethod{source: nil},
		err:            &ZWithKeyCmdErrMethod{source: nil},
	}
}

func NewZWithKeyCmdClassFrom(source *v9src.ZWithKeyCmd) data.ClassStmt {
	return &ZWithKeyCmdClass{
		source:         source,
		setErr:         &ZWithKeyCmdSetErrMethod{source: source},
		setVal:         &ZWithKeyCmdSetValMethod{source: source},
		fullName:       &ZWithKeyCmdFullNameMethod{source: source},
		setFirstKeyPos: &ZWithKeyCmdSetFirstKeyPosMethod{source: source},
		val:            &ZWithKeyCmdValMethod{source: source},
		args:           &ZWithKeyCmdArgsMethod{source: source},
		result:         &ZWithKeyCmdResultMethod{source: source},
		string:         &ZWithKeyCmdStringMethod{source: source},
		err:            &ZWithKeyCmdErrMethod{source: source},
		name:           &ZWithKeyCmdNameMethod{source: source},
	}
}

type ZWithKeyCmdClass struct {
	node.Node
	source         *v9src.ZWithKeyCmd
	err            data.Method
	fullName       data.Method
	name           data.Method
	setErr         data.Method
	args           data.Method
	val            data.Method
	string         data.Method
	result         data.Method
	setFirstKeyPos data.Method
	setVal         data.Method
}

func (s *ZWithKeyCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewZWithKeyCmdClassFrom(&v9src.ZWithKeyCmd{}), ctx.CreateBaseContext()), nil
}

func (s *ZWithKeyCmdClass) GetName() string         { return "redis\\ZWithKeyCmd" }
func (s *ZWithKeyCmdClass) GetExtend() *string      { return nil }
func (s *ZWithKeyCmdClass) GetImplements() []string { return nil }
func (s *ZWithKeyCmdClass) AsString() string        { return "ZWithKeyCmd{}" }
func (s *ZWithKeyCmdClass) GetSource() any          { return s.source }
func (s *ZWithKeyCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "args":
		return s.args, true
	case "name":
		return s.name, true
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	case "setVal":
		return s.setVal, true
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "string":
		return s.string, true
	case "val":
		return s.val, true
	}
	return nil, false
}

func (s *ZWithKeyCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.string,
		s.args,
		s.fullName,
		s.name,
		s.setErr,
		s.setVal,
		s.setFirstKeyPos,
		s.val,
		s.err,
		s.result,
	}
}

func (s *ZWithKeyCmdClass) GetConstruct() data.Method { return nil }

func (s *ZWithKeyCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *ZWithKeyCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *ZWithKeyCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
