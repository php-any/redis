package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewStatusCmdClass() data.ClassStmt {
	return &StatusCmdClass{
		source:         nil,
		setErr:         &StatusCmdSetErrMethod{source: nil},
		setVal:         &StatusCmdSetValMethod{source: nil},
		string:         &StatusCmdStringMethod{source: nil},
		fullName:       &StatusCmdFullNameMethod{source: nil},
		args:           &StatusCmdArgsMethod{source: nil},
		bytes:          &StatusCmdBytesMethod{source: nil},
		err:            &StatusCmdErrMethod{source: nil},
		result:         &StatusCmdResultMethod{source: nil},
		val:            &StatusCmdValMethod{source: nil},
		name:           &StatusCmdNameMethod{source: nil},
		setFirstKeyPos: &StatusCmdSetFirstKeyPosMethod{source: nil},
	}
}

func NewStatusCmdClassFrom(source *v9src.StatusCmd) data.ClassStmt {
	return &StatusCmdClass{
		source:         source,
		setFirstKeyPos: &StatusCmdSetFirstKeyPosMethod{source: source},
		setVal:         &StatusCmdSetValMethod{source: source},
		fullName:       &StatusCmdFullNameMethod{source: source},
		result:         &StatusCmdResultMethod{source: source},
		string:         &StatusCmdStringMethod{source: source},
		args:           &StatusCmdArgsMethod{source: source},
		err:            &StatusCmdErrMethod{source: source},
		name:           &StatusCmdNameMethod{source: source},
		setErr:         &StatusCmdSetErrMethod{source: source},
		bytes:          &StatusCmdBytesMethod{source: source},
		val:            &StatusCmdValMethod{source: source},
	}
}

type StatusCmdClass struct {
	node.Node
	source         *v9src.StatusCmd
	args           data.Method
	setFirstKeyPos data.Method
	setVal         data.Method
	err            data.Method
	name           data.Method
	result         data.Method
	string         data.Method
	bytes          data.Method
	fullName       data.Method
	val            data.Method
	setErr         data.Method
}

func (s *StatusCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewStatusCmdClassFrom(&v9src.StatusCmd{}), ctx.CreateBaseContext()), nil
}

func (s *StatusCmdClass) GetName() string         { return "redis\\StatusCmd" }
func (s *StatusCmdClass) GetExtend() *string      { return nil }
func (s *StatusCmdClass) GetImplements() []string { return nil }
func (s *StatusCmdClass) AsString() string        { return "StatusCmd{}" }
func (s *StatusCmdClass) GetSource() any          { return s.source }
func (s *StatusCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "setErr":
		return s.setErr, true
	case "args":
		return s.args, true
	case "bytes":
		return s.bytes, true
	case "fullName":
		return s.fullName, true
	case "string":
		return s.string, true
	case "result":
		return s.result, true
	case "setVal":
		return s.setVal, true
	case "err":
		return s.err, true
	case "name":
		return s.name, true
	}
	return nil, false
}

func (s *StatusCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setVal,
		s.result,
		s.setFirstKeyPos,
		s.val,
		s.fullName,
		s.bytes,
		s.err,
		s.name,
		s.setErr,
		s.string,
		s.args,
	}
}

func (s *StatusCmdClass) GetConstruct() data.Method { return nil }

func (s *StatusCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *StatusCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *StatusCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
