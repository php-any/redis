package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewScanCmdClass() data.ClassStmt {
	return &ScanCmdClass{
		source:         nil,
		iterator:       &ScanCmdIteratorMethod{source: nil},
		err:            &ScanCmdErrMethod{source: nil},
		fullName:       &ScanCmdFullNameMethod{source: nil},
		args:           &ScanCmdArgsMethod{source: nil},
		setErr:         &ScanCmdSetErrMethod{source: nil},
		setVal:         &ScanCmdSetValMethod{source: nil},
		name:           &ScanCmdNameMethod{source: nil},
		result:         &ScanCmdResultMethod{source: nil},
		setFirstKeyPos: &ScanCmdSetFirstKeyPosMethod{source: nil},
		string:         &ScanCmdStringMethod{source: nil},
		val:            &ScanCmdValMethod{source: nil},
	}
}

func NewScanCmdClassFrom(source *v9src.ScanCmd) data.ClassStmt {
	return &ScanCmdClass{
		source:         source,
		result:         &ScanCmdResultMethod{source: source},
		setErr:         &ScanCmdSetErrMethod{source: source},
		setFirstKeyPos: &ScanCmdSetFirstKeyPosMethod{source: source},
		string:         &ScanCmdStringMethod{source: source},
		val:            &ScanCmdValMethod{source: source},
		err:            &ScanCmdErrMethod{source: source},
		name:           &ScanCmdNameMethod{source: source},
		setVal:         &ScanCmdSetValMethod{source: source},
		args:           &ScanCmdArgsMethod{source: source},
		fullName:       &ScanCmdFullNameMethod{source: source},
		iterator:       &ScanCmdIteratorMethod{source: source},
	}
}

type ScanCmdClass struct {
	node.Node
	source         *v9src.ScanCmd
	setFirstKeyPos data.Method
	fullName       data.Method
	setVal         data.Method
	val            data.Method
	err            data.Method
	name           data.Method
	setErr         data.Method
	args           data.Method
	string         data.Method
	iterator       data.Method
	result         data.Method
}

func (s *ScanCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewScanCmdClassFrom(&v9src.ScanCmd{}), ctx.CreateBaseContext()), nil
}

func (s *ScanCmdClass) GetName() string         { return "redis\\ScanCmd" }
func (s *ScanCmdClass) GetExtend() *string      { return nil }
func (s *ScanCmdClass) GetImplements() []string { return nil }
func (s *ScanCmdClass) AsString() string        { return "ScanCmd{}" }
func (s *ScanCmdClass) GetSource() any          { return s.source }
func (s *ScanCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setVal":
		return s.setVal, true
	case "iterator":
		return s.iterator, true
	case "name":
		return s.name, true
	case "val":
		return s.val, true
	case "setErr":
		return s.setErr, true
	case "args":
		return s.args, true
	case "fullName":
		return s.fullName, true
	case "string":
		return s.string, true
	case "err":
		return s.err, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	}
	return nil, false
}

func (s *ScanCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.result,
		s.setErr,
		s.string,
		s.args,
		s.err,
		s.iterator,
		s.val,
		s.fullName,
		s.setFirstKeyPos,
		s.setVal,
		s.name,
	}
}

func (s *ScanCmdClass) GetConstruct() data.Method { return nil }

func (s *ScanCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *ScanCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *ScanCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
