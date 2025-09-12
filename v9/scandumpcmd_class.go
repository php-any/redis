package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewScanDumpCmdClass() data.ClassStmt {
	return &ScanDumpCmdClass{
		source:         nil,
		name:           &ScanDumpCmdNameMethod{source: nil},
		fullName:       &ScanDumpCmdFullNameMethod{source: nil},
		result:         &ScanDumpCmdResultMethod{source: nil},
		string:         &ScanDumpCmdStringMethod{source: nil},
		val:            &ScanDumpCmdValMethod{source: nil},
		args:           &ScanDumpCmdArgsMethod{source: nil},
		err:            &ScanDumpCmdErrMethod{source: nil},
		setErr:         &ScanDumpCmdSetErrMethod{source: nil},
		setVal:         &ScanDumpCmdSetValMethod{source: nil},
		setFirstKeyPos: &ScanDumpCmdSetFirstKeyPosMethod{source: nil},
	}
}

func NewScanDumpCmdClassFrom(source *v9src.ScanDumpCmd) data.ClassStmt {
	return &ScanDumpCmdClass{
		source:         source,
		name:           &ScanDumpCmdNameMethod{source: source},
		val:            &ScanDumpCmdValMethod{source: source},
		result:         &ScanDumpCmdResultMethod{source: source},
		setFirstKeyPos: &ScanDumpCmdSetFirstKeyPosMethod{source: source},
		fullName:       &ScanDumpCmdFullNameMethod{source: source},
		setErr:         &ScanDumpCmdSetErrMethod{source: source},
		setVal:         &ScanDumpCmdSetValMethod{source: source},
		string:         &ScanDumpCmdStringMethod{source: source},
		err:            &ScanDumpCmdErrMethod{source: source},
		args:           &ScanDumpCmdArgsMethod{source: source},
	}
}

type ScanDumpCmdClass struct {
	node.Node
	source         *v9src.ScanDumpCmd
	setFirstKeyPos data.Method
	string         data.Method
	name           data.Method
	setVal         data.Method
	args           data.Method
	err            data.Method
	fullName       data.Method
	setErr         data.Method
	val            data.Method
	result         data.Method
}

func (s *ScanDumpCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewScanDumpCmdClassFrom(&v9src.ScanDumpCmd{}), ctx.CreateBaseContext()), nil
}

func (s *ScanDumpCmdClass) GetName() string         { return "redis\\ScanDumpCmd" }
func (s *ScanDumpCmdClass) GetExtend() *string      { return nil }
func (s *ScanDumpCmdClass) GetImplements() []string { return nil }
func (s *ScanDumpCmdClass) AsString() string        { return "ScanDumpCmd{}" }
func (s *ScanDumpCmdClass) GetSource() any          { return s.source }
func (s *ScanDumpCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "name":
		return s.name, true
	case "setErr":
		return s.setErr, true
	case "fullName":
		return s.fullName, true
	case "result":
		return s.result, true
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	}
	return nil, false
}

func (s *ScanDumpCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.val,
		s.name,
		s.setFirstKeyPos,
		s.err,
		s.fullName,
		s.result,
		s.args,
		s.setErr,
		s.setVal,
		s.string,
	}
}

func (s *ScanDumpCmdClass) GetConstruct() data.Method { return nil }

func (s *ScanDumpCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *ScanDumpCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *ScanDumpCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
