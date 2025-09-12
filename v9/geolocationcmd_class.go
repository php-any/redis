package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewGeoLocationCmdClass() data.ClassStmt {
	return &GeoLocationCmdClass{
		source:         nil,
		fullName:       &GeoLocationCmdFullNameMethod{source: nil},
		string:         &GeoLocationCmdStringMethod{source: nil},
		args:           &GeoLocationCmdArgsMethod{source: nil},
		result:         &GeoLocationCmdResultMethod{source: nil},
		setFirstKeyPos: &GeoLocationCmdSetFirstKeyPosMethod{source: nil},
		val:            &GeoLocationCmdValMethod{source: nil},
		name:           &GeoLocationCmdNameMethod{source: nil},
		err:            &GeoLocationCmdErrMethod{source: nil},
		setErr:         &GeoLocationCmdSetErrMethod{source: nil},
		setVal:         &GeoLocationCmdSetValMethod{source: nil},
	}
}

func NewGeoLocationCmdClassFrom(source *v9src.GeoLocationCmd) data.ClassStmt {
	return &GeoLocationCmdClass{
		source:         source,
		args:           &GeoLocationCmdArgsMethod{source: source},
		fullName:       &GeoLocationCmdFullNameMethod{source: source},
		name:           &GeoLocationCmdNameMethod{source: source},
		setVal:         &GeoLocationCmdSetValMethod{source: source},
		setFirstKeyPos: &GeoLocationCmdSetFirstKeyPosMethod{source: source},
		string:         &GeoLocationCmdStringMethod{source: source},
		err:            &GeoLocationCmdErrMethod{source: source},
		result:         &GeoLocationCmdResultMethod{source: source},
		setErr:         &GeoLocationCmdSetErrMethod{source: source},
		val:            &GeoLocationCmdValMethod{source: source},
	}
}

type GeoLocationCmdClass struct {
	node.Node
	source         *v9src.GeoLocationCmd
	setFirstKeyPos data.Method
	setVal         data.Method
	string         data.Method
	setErr         data.Method
	args           data.Method
	fullName       data.Method
	name           data.Method
	err            data.Method
	result         data.Method
	val            data.Method
}

func (s *GeoLocationCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewGeoLocationCmdClassFrom(&v9src.GeoLocationCmd{}), ctx.CreateBaseContext()), nil
}

func (s *GeoLocationCmdClass) GetName() string         { return "redis\\GeoLocationCmd" }
func (s *GeoLocationCmdClass) GetExtend() *string      { return nil }
func (s *GeoLocationCmdClass) GetImplements() []string { return nil }
func (s *GeoLocationCmdClass) AsString() string        { return "GeoLocationCmd{}" }
func (s *GeoLocationCmdClass) GetSource() any          { return s.source }
func (s *GeoLocationCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setErr":
		return s.setErr, true
	case "result":
		return s.result, true
	case "setVal":
		return s.setVal, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "string":
		return s.string, true
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "name":
		return s.name, true
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	}
	return nil, false
}

func (s *GeoLocationCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.val,
		s.err,
		s.result,
		s.setVal,
		s.fullName,
		s.args,
		s.name,
		s.setErr,
		s.setFirstKeyPos,
		s.string,
	}
}

func (s *GeoLocationCmdClass) GetConstruct() data.Method { return nil }

func (s *GeoLocationCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *GeoLocationCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *GeoLocationCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
