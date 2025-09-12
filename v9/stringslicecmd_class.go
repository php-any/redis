package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewStringSliceCmdClass() data.ClassStmt {
	return &StringSliceCmdClass{
		source:         nil,
		setErr:         &StringSliceCmdSetErrMethod{source: nil},
		val:            &StringSliceCmdValMethod{source: nil},
		scanSlice:      &StringSliceCmdScanSliceMethod{source: nil},
		args:           &StringSliceCmdArgsMethod{source: nil},
		err:            &StringSliceCmdErrMethod{source: nil},
		setVal:         &StringSliceCmdSetValMethod{source: nil},
		fullName:       &StringSliceCmdFullNameMethod{source: nil},
		name:           &StringSliceCmdNameMethod{source: nil},
		setFirstKeyPos: &StringSliceCmdSetFirstKeyPosMethod{source: nil},
		string:         &StringSliceCmdStringMethod{source: nil},
		result:         &StringSliceCmdResultMethod{source: nil},
	}
}

func NewStringSliceCmdClassFrom(source *v9src.StringSliceCmd) data.ClassStmt {
	return &StringSliceCmdClass{
		source:         source,
		scanSlice:      &StringSliceCmdScanSliceMethod{source: source},
		name:           &StringSliceCmdNameMethod{source: source},
		setErr:         &StringSliceCmdSetErrMethod{source: source},
		val:            &StringSliceCmdValMethod{source: source},
		args:           &StringSliceCmdArgsMethod{source: source},
		fullName:       &StringSliceCmdFullNameMethod{source: source},
		setFirstKeyPos: &StringSliceCmdSetFirstKeyPosMethod{source: source},
		setVal:         &StringSliceCmdSetValMethod{source: source},
		string:         &StringSliceCmdStringMethod{source: source},
		err:            &StringSliceCmdErrMethod{source: source},
		result:         &StringSliceCmdResultMethod{source: source},
	}
}

type StringSliceCmdClass struct {
	node.Node
	source         *v9src.StringSliceCmd
	setVal         data.Method
	val            data.Method
	args           data.Method
	scanSlice      data.Method
	err            data.Method
	result         data.Method
	setFirstKeyPos data.Method
	string         data.Method
	fullName       data.Method
	name           data.Method
	setErr         data.Method
}

func (s *StringSliceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewStringSliceCmdClassFrom(&v9src.StringSliceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *StringSliceCmdClass) GetName() string         { return "redis\\StringSliceCmd" }
func (s *StringSliceCmdClass) GetExtend() *string      { return nil }
func (s *StringSliceCmdClass) GetImplements() []string { return nil }
func (s *StringSliceCmdClass) AsString() string        { return "StringSliceCmd{}" }
func (s *StringSliceCmdClass) GetSource() any          { return s.source }
func (s *StringSliceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "args":
		return s.args, true
	case "name":
		return s.name, true
	case "setErr":
		return s.setErr, true
	case "setVal":
		return s.setVal, true
	case "result":
		return s.result, true
	case "val":
		return s.val, true
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "scanSlice":
		return s.scanSlice, true
	case "string":
		return s.string, true
	}
	return nil, false
}

func (s *StringSliceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.name,
		s.err,
		s.result,
		s.setVal,
		s.args,
		s.fullName,
		s.setFirstKeyPos,
		s.string,
		s.scanSlice,
		s.setErr,
		s.val,
	}
}

func (s *StringSliceCmdClass) GetConstruct() data.Method { return nil }

func (s *StringSliceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *StringSliceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *StringSliceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
