package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTSynDumpCmdClass() data.ClassStmt {
	return &FTSynDumpCmdClass{
		source:         nil,
		rawResult:      &FTSynDumpCmdRawResultMethod{source: nil},
		setErr:         &FTSynDumpCmdSetErrMethod{source: nil},
		string:         &FTSynDumpCmdStringMethod{source: nil},
		result:         &FTSynDumpCmdResultMethod{source: nil},
		setVal:         &FTSynDumpCmdSetValMethod{source: nil},
		fullName:       &FTSynDumpCmdFullNameMethod{source: nil},
		val:            &FTSynDumpCmdValMethod{source: nil},
		args:           &FTSynDumpCmdArgsMethod{source: nil},
		err:            &FTSynDumpCmdErrMethod{source: nil},
		rawVal:         &FTSynDumpCmdRawValMethod{source: nil},
		setFirstKeyPos: &FTSynDumpCmdSetFirstKeyPosMethod{source: nil},
		name:           &FTSynDumpCmdNameMethod{source: nil},
	}
}

func NewFTSynDumpCmdClassFrom(source *v9src.FTSynDumpCmd) data.ClassStmt {
	return &FTSynDumpCmdClass{
		source:         source,
		setFirstKeyPos: &FTSynDumpCmdSetFirstKeyPosMethod{source: source},
		val:            &FTSynDumpCmdValMethod{source: source},
		err:            &FTSynDumpCmdErrMethod{source: source},
		setErr:         &FTSynDumpCmdSetErrMethod{source: source},
		args:           &FTSynDumpCmdArgsMethod{source: source},
		string:         &FTSynDumpCmdStringMethod{source: source},
		fullName:       &FTSynDumpCmdFullNameMethod{source: source},
		name:           &FTSynDumpCmdNameMethod{source: source},
		result:         &FTSynDumpCmdResultMethod{source: source},
		setVal:         &FTSynDumpCmdSetValMethod{source: source},
		rawResult:      &FTSynDumpCmdRawResultMethod{source: source},
		rawVal:         &FTSynDumpCmdRawValMethod{source: source},
	}
}

type FTSynDumpCmdClass struct {
	node.Node
	source         *v9src.FTSynDumpCmd
	setErr         data.Method
	setFirstKeyPos data.Method
	args           data.Method
	err            data.Method
	string         data.Method
	fullName       data.Method
	rawVal         data.Method
	result         data.Method
	rawResult      data.Method
	setVal         data.Method
	val            data.Method
	name           data.Method
}

func (s *FTSynDumpCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTSynDumpCmdClassFrom(&v9src.FTSynDumpCmd{}), ctx.CreateBaseContext()), nil
}

func (s *FTSynDumpCmdClass) GetName() string         { return "redis\\FTSynDumpCmd" }
func (s *FTSynDumpCmdClass) GetExtend() *string      { return nil }
func (s *FTSynDumpCmdClass) GetImplements() []string { return nil }
func (s *FTSynDumpCmdClass) AsString() string        { return "FTSynDumpCmd{}" }
func (s *FTSynDumpCmdClass) GetSource() any          { return s.source }
func (s *FTSynDumpCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setErr":
		return s.setErr, true
	case "string":
		return s.string, true
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	case "rawResult":
		return s.rawResult, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "result":
		return s.result, true
	case "setVal":
		return s.setVal, true
	case "args":
		return s.args, true
	case "name":
		return s.name, true
	case "rawVal":
		return s.rawVal, true
	}
	return nil, false
}

func (s *FTSynDumpCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.rawVal,
		s.setFirstKeyPos,
		s.string,
		s.err,
		s.fullName,
		s.name,
		s.result,
		s.setErr,
		s.setVal,
		s.val,
		s.args,
		s.rawResult,
	}
}

func (s *FTSynDumpCmdClass) GetConstruct() data.Method { return nil }

func (s *FTSynDumpCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTSynDumpCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *FTSynDumpCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
