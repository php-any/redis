package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewGeoSearchLocationCmdClass() data.ClassStmt {
	return &GeoSearchLocationCmdClass{
		source:         nil,
		setVal:         &GeoSearchLocationCmdSetValMethod{source: nil},
		fullName:       &GeoSearchLocationCmdFullNameMethod{source: nil},
		setErr:         &GeoSearchLocationCmdSetErrMethod{source: nil},
		setFirstKeyPos: &GeoSearchLocationCmdSetFirstKeyPosMethod{source: nil},
		args:           &GeoSearchLocationCmdArgsMethod{source: nil},
		err:            &GeoSearchLocationCmdErrMethod{source: nil},
		name:           &GeoSearchLocationCmdNameMethod{source: nil},
		result:         &GeoSearchLocationCmdResultMethod{source: nil},
		val:            &GeoSearchLocationCmdValMethod{source: nil},
		string:         &GeoSearchLocationCmdStringMethod{source: nil},
	}
}

func NewGeoSearchLocationCmdClassFrom(source *v9src.GeoSearchLocationCmd) data.ClassStmt {
	return &GeoSearchLocationCmdClass{
		source:         source,
		args:           &GeoSearchLocationCmdArgsMethod{source: source},
		err:            &GeoSearchLocationCmdErrMethod{source: source},
		val:            &GeoSearchLocationCmdValMethod{source: source},
		fullName:       &GeoSearchLocationCmdFullNameMethod{source: source},
		name:           &GeoSearchLocationCmdNameMethod{source: source},
		setFirstKeyPos: &GeoSearchLocationCmdSetFirstKeyPosMethod{source: source},
		setErr:         &GeoSearchLocationCmdSetErrMethod{source: source},
		setVal:         &GeoSearchLocationCmdSetValMethod{source: source},
		string:         &GeoSearchLocationCmdStringMethod{source: source},
		result:         &GeoSearchLocationCmdResultMethod{source: source},
	}
}

type GeoSearchLocationCmdClass struct {
	node.Node
	source         *v9src.GeoSearchLocationCmd
	string         data.Method
	val            data.Method
	args           data.Method
	setFirstKeyPos data.Method
	fullName       data.Method
	name           data.Method
	result         data.Method
	err            data.Method
	setVal         data.Method
	setErr         data.Method
}

func (s *GeoSearchLocationCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewGeoSearchLocationCmdClassFrom(&v9src.GeoSearchLocationCmd{}), ctx.CreateBaseContext()), nil
}

func (s *GeoSearchLocationCmdClass) GetName() string         { return "redis\\GeoSearchLocationCmd" }
func (s *GeoSearchLocationCmdClass) GetExtend() *string      { return nil }
func (s *GeoSearchLocationCmdClass) GetImplements() []string { return nil }
func (s *GeoSearchLocationCmdClass) AsString() string        { return "GeoSearchLocationCmd{}" }
func (s *GeoSearchLocationCmdClass) GetSource() any          { return s.source }
func (s *GeoSearchLocationCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "name":
		return s.name, true
	case "setErr":
		return s.setErr, true
	case "err":
		return s.err, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "setVal":
		return s.setVal, true
	case "result":
		return s.result, true
	case "string":
		return s.string, true
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "fullName":
		return s.fullName, true
	}
	return nil, false
}

func (s *GeoSearchLocationCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.args,
		s.setErr,
		s.setFirstKeyPos,
		s.setVal,
		s.string,
		s.val,
		s.fullName,
		s.name,
		s.result,
		s.err,
	}
}

func (s *GeoSearchLocationCmdClass) GetConstruct() data.Method { return nil }

func (s *GeoSearchLocationCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *GeoSearchLocationCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *GeoSearchLocationCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
