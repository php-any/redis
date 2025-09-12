package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewBoolSliceCmdClass() data.ClassStmt {
	return &BoolSliceCmdClass{
		source:         nil,
		err:            &BoolSliceCmdErrMethod{source: nil},
		setErr:         &BoolSliceCmdSetErrMethod{source: nil},
		string:         &BoolSliceCmdStringMethod{source: nil},
		result:         &BoolSliceCmdResultMethod{source: nil},
		val:            &BoolSliceCmdValMethod{source: nil},
		args:           &BoolSliceCmdArgsMethod{source: nil},
		fullName:       &BoolSliceCmdFullNameMethod{source: nil},
		name:           &BoolSliceCmdNameMethod{source: nil},
		setFirstKeyPos: &BoolSliceCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &BoolSliceCmdSetValMethod{source: nil},
	}
}

func NewBoolSliceCmdClassFrom(source *v9src.BoolSliceCmd) data.ClassStmt {
	return &BoolSliceCmdClass{
		source:         source,
		setVal:         &BoolSliceCmdSetValMethod{source: source},
		string:         &BoolSliceCmdStringMethod{source: source},
		fullName:       &BoolSliceCmdFullNameMethod{source: source},
		setFirstKeyPos: &BoolSliceCmdSetFirstKeyPosMethod{source: source},
		val:            &BoolSliceCmdValMethod{source: source},
		args:           &BoolSliceCmdArgsMethod{source: source},
		name:           &BoolSliceCmdNameMethod{source: source},
		result:         &BoolSliceCmdResultMethod{source: source},
		setErr:         &BoolSliceCmdSetErrMethod{source: source},
		err:            &BoolSliceCmdErrMethod{source: source},
	}
}

type BoolSliceCmdClass struct {
	node.Node
	source         *v9src.BoolSliceCmd
	result         data.Method
	err            data.Method
	setVal         data.Method
	val            data.Method
	name           data.Method
	setFirstKeyPos data.Method
	fullName       data.Method
	setErr         data.Method
	string         data.Method
	args           data.Method
}

func (s *BoolSliceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewBoolSliceCmdClassFrom(&v9src.BoolSliceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *BoolSliceCmdClass) GetName() string         { return "redis\\BoolSliceCmd" }
func (s *BoolSliceCmdClass) GetExtend() *string      { return nil }
func (s *BoolSliceCmdClass) GetImplements() []string { return nil }
func (s *BoolSliceCmdClass) AsString() string        { return "BoolSliceCmd{}" }
func (s *BoolSliceCmdClass) GetSource() any          { return s.source }
func (s *BoolSliceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "name":
		return s.name, true
	case "fullName":
		return s.fullName, true
	case "setErr":
		return s.setErr, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	case "args":
		return s.args, true
	case "val":
		return s.val, true
	case "err":
		return s.err, true
	}
	return nil, false
}

func (s *BoolSliceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.result,
		s.err,
		s.setErr,
		s.setFirstKeyPos,
		s.setVal,
		s.args,
		s.name,
		s.string,
		s.val,
		s.fullName,
	}
}

func (s *BoolSliceCmdClass) GetConstruct() data.Method { return nil }

func (s *BoolSliceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *BoolSliceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *BoolSliceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
