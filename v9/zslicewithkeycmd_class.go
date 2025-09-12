package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewZSliceWithKeyCmdClass() data.ClassStmt {
	return &ZSliceWithKeyCmdClass{
		source:         nil,
		string:         &ZSliceWithKeyCmdStringMethod{source: nil},
		name:           &ZSliceWithKeyCmdNameMethod{source: nil},
		setFirstKeyPos: &ZSliceWithKeyCmdSetFirstKeyPosMethod{source: nil},
		args:           &ZSliceWithKeyCmdArgsMethod{source: nil},
		setErr:         &ZSliceWithKeyCmdSetErrMethod{source: nil},
		err:            &ZSliceWithKeyCmdErrMethod{source: nil},
		result:         &ZSliceWithKeyCmdResultMethod{source: nil},
		setVal:         &ZSliceWithKeyCmdSetValMethod{source: nil},
		val:            &ZSliceWithKeyCmdValMethod{source: nil},
		fullName:       &ZSliceWithKeyCmdFullNameMethod{source: nil},
	}
}

func NewZSliceWithKeyCmdClassFrom(source *v9src.ZSliceWithKeyCmd) data.ClassStmt {
	return &ZSliceWithKeyCmdClass{
		source:         source,
		fullName:       &ZSliceWithKeyCmdFullNameMethod{source: source},
		result:         &ZSliceWithKeyCmdResultMethod{source: source},
		setErr:         &ZSliceWithKeyCmdSetErrMethod{source: source},
		string:         &ZSliceWithKeyCmdStringMethod{source: source},
		args:           &ZSliceWithKeyCmdArgsMethod{source: source},
		setFirstKeyPos: &ZSliceWithKeyCmdSetFirstKeyPosMethod{source: source},
		val:            &ZSliceWithKeyCmdValMethod{source: source},
		err:            &ZSliceWithKeyCmdErrMethod{source: source},
		name:           &ZSliceWithKeyCmdNameMethod{source: source},
		setVal:         &ZSliceWithKeyCmdSetValMethod{source: source},
	}
}

type ZSliceWithKeyCmdClass struct {
	node.Node
	source         *v9src.ZSliceWithKeyCmd
	name           data.Method
	setVal         data.Method
	fullName       data.Method
	setErr         data.Method
	setFirstKeyPos data.Method
	val            data.Method
	args           data.Method
	result         data.Method
	string         data.Method
	err            data.Method
}

func (s *ZSliceWithKeyCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewZSliceWithKeyCmdClassFrom(&v9src.ZSliceWithKeyCmd{}), ctx.CreateBaseContext()), nil
}

func (s *ZSliceWithKeyCmdClass) GetName() string         { return "redis\\ZSliceWithKeyCmd" }
func (s *ZSliceWithKeyCmdClass) GetExtend() *string      { return nil }
func (s *ZSliceWithKeyCmdClass) GetImplements() []string { return nil }
func (s *ZSliceWithKeyCmdClass) AsString() string        { return "ZSliceWithKeyCmd{}" }
func (s *ZSliceWithKeyCmdClass) GetSource() any          { return s.source }
func (s *ZSliceWithKeyCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "args":
		return s.args, true
	case "setErr":
		return s.setErr, true
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	case "err":
		return s.err, true
	case "val":
		return s.val, true
	case "name":
		return s.name, true
	case "fullName":
		return s.fullName, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	}
	return nil, false
}

func (s *ZSliceWithKeyCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setErr,
		s.setFirstKeyPos,
		s.val,
		s.args,
		s.setVal,
		s.fullName,
		s.string,
		s.err,
		s.name,
		s.result,
	}
}

func (s *ZSliceWithKeyCmdClass) GetConstruct() data.Method { return nil }

func (s *ZSliceWithKeyCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *ZSliceWithKeyCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *ZSliceWithKeyCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
