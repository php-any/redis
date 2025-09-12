package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewSliceCmdClass() data.ClassStmt {
	return &SliceCmdClass{
		source:         nil,
		val:            &SliceCmdValMethod{source: nil},
		err:            &SliceCmdErrMethod{source: nil},
		fullName:       &SliceCmdFullNameMethod{source: nil},
		args:           &SliceCmdArgsMethod{source: nil},
		result:         &SliceCmdResultMethod{source: nil},
		scan:           &SliceCmdScanMethod{source: nil},
		setErr:         &SliceCmdSetErrMethod{source: nil},
		setFirstKeyPos: &SliceCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &SliceCmdSetValMethod{source: nil},
		name:           &SliceCmdNameMethod{source: nil},
		string:         &SliceCmdStringMethod{source: nil},
	}
}

func NewSliceCmdClassFrom(source *v9src.SliceCmd) data.ClassStmt {
	return &SliceCmdClass{
		source:         source,
		err:            &SliceCmdErrMethod{source: source},
		fullName:       &SliceCmdFullNameMethod{source: source},
		result:         &SliceCmdResultMethod{source: source},
		setFirstKeyPos: &SliceCmdSetFirstKeyPosMethod{source: source},
		setVal:         &SliceCmdSetValMethod{source: source},
		args:           &SliceCmdArgsMethod{source: source},
		string:         &SliceCmdStringMethod{source: source},
		name:           &SliceCmdNameMethod{source: source},
		val:            &SliceCmdValMethod{source: source},
		scan:           &SliceCmdScanMethod{source: source},
		setErr:         &SliceCmdSetErrMethod{source: source},
	}
}

type SliceCmdClass struct {
	node.Node
	source         *v9src.SliceCmd
	setVal         data.Method
	fullName       data.Method
	name           data.Method
	string         data.Method
	err            data.Method
	val            data.Method
	result         data.Method
	scan           data.Method
	args           data.Method
	setErr         data.Method
	setFirstKeyPos data.Method
}

func (s *SliceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewSliceCmdClassFrom(&v9src.SliceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *SliceCmdClass) GetName() string         { return "redis\\SliceCmd" }
func (s *SliceCmdClass) GetExtend() *string      { return nil }
func (s *SliceCmdClass) GetImplements() []string { return nil }
func (s *SliceCmdClass) AsString() string        { return "SliceCmd{}" }
func (s *SliceCmdClass) GetSource() any          { return s.source }
func (s *SliceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "args":
		return s.args, true
	case "name":
		return s.name, true
	case "setVal":
		return s.setVal, true
	case "result":
		return s.result, true
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	case "scan":
		return s.scan, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "setErr":
		return s.setErr, true
	case "string":
		return s.string, true
	}
	return nil, false
}

func (s *SliceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.err,
		s.name,
		s.result,
		s.fullName,
		s.setErr,
		s.setFirstKeyPos,
		s.val,
		s.scan,
		s.setVal,
		s.string,
		s.args,
	}
}

func (s *SliceCmdClass) GetConstruct() data.Method { return nil }

func (s *SliceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *SliceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *SliceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
