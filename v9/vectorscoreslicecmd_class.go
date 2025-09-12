package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewVectorScoreSliceCmdClass() data.ClassStmt {
	return &VectorScoreSliceCmdClass{
		source:         nil,
		setVal:         &VectorScoreSliceCmdSetValMethod{source: nil},
		err:            &VectorScoreSliceCmdErrMethod{source: nil},
		string:         &VectorScoreSliceCmdStringMethod{source: nil},
		fullName:       &VectorScoreSliceCmdFullNameMethod{source: nil},
		name:           &VectorScoreSliceCmdNameMethod{source: nil},
		setFirstKeyPos: &VectorScoreSliceCmdSetFirstKeyPosMethod{source: nil},
		val:            &VectorScoreSliceCmdValMethod{source: nil},
		args:           &VectorScoreSliceCmdArgsMethod{source: nil},
		setErr:         &VectorScoreSliceCmdSetErrMethod{source: nil},
		result:         &VectorScoreSliceCmdResultMethod{source: nil},
	}
}

func NewVectorScoreSliceCmdClassFrom(source *v9src.VectorScoreSliceCmd) data.ClassStmt {
	return &VectorScoreSliceCmdClass{
		source:         source,
		name:           &VectorScoreSliceCmdNameMethod{source: source},
		result:         &VectorScoreSliceCmdResultMethod{source: source},
		setErr:         &VectorScoreSliceCmdSetErrMethod{source: source},
		setFirstKeyPos: &VectorScoreSliceCmdSetFirstKeyPosMethod{source: source},
		string:         &VectorScoreSliceCmdStringMethod{source: source},
		val:            &VectorScoreSliceCmdValMethod{source: source},
		args:           &VectorScoreSliceCmdArgsMethod{source: source},
		setVal:         &VectorScoreSliceCmdSetValMethod{source: source},
		err:            &VectorScoreSliceCmdErrMethod{source: source},
		fullName:       &VectorScoreSliceCmdFullNameMethod{source: source},
	}
}

type VectorScoreSliceCmdClass struct {
	node.Node
	source         *v9src.VectorScoreSliceCmd
	setErr         data.Method
	setVal         data.Method
	val            data.Method
	result         data.Method
	args           data.Method
	err            data.Method
	fullName       data.Method
	setFirstKeyPos data.Method
	name           data.Method
	string         data.Method
}

func (s *VectorScoreSliceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewVectorScoreSliceCmdClassFrom(&v9src.VectorScoreSliceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *VectorScoreSliceCmdClass) GetName() string         { return "redis\\VectorScoreSliceCmd" }
func (s *VectorScoreSliceCmdClass) GetExtend() *string      { return nil }
func (s *VectorScoreSliceCmdClass) GetImplements() []string { return nil }
func (s *VectorScoreSliceCmdClass) AsString() string        { return "VectorScoreSliceCmd{}" }
func (s *VectorScoreSliceCmdClass) GetSource() any          { return s.source }
func (s *VectorScoreSliceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "string":
		return s.string, true
	case "fullName":
		return s.fullName, true
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "setVal":
		return s.setVal, true
	case "name":
		return s.name, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	}
	return nil, false
}

func (s *VectorScoreSliceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.args,
		s.name,
		s.err,
		s.setErr,
		s.setFirstKeyPos,
		s.fullName,
		s.result,
		s.string,
		s.setVal,
		s.val,
	}
}

func (s *VectorScoreSliceCmdClass) GetConstruct() data.Method { return nil }

func (s *VectorScoreSliceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *VectorScoreSliceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *VectorScoreSliceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
