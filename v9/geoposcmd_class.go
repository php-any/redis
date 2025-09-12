package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewGeoPosCmdClass() data.ClassStmt {
	return &GeoPosCmdClass{
		source:         nil,
		val:            &GeoPosCmdValMethod{source: nil},
		result:         &GeoPosCmdResultMethod{source: nil},
		args:           &GeoPosCmdArgsMethod{source: nil},
		err:            &GeoPosCmdErrMethod{source: nil},
		fullName:       &GeoPosCmdFullNameMethod{source: nil},
		setFirstKeyPos: &GeoPosCmdSetFirstKeyPosMethod{source: nil},
		name:           &GeoPosCmdNameMethod{source: nil},
		setErr:         &GeoPosCmdSetErrMethod{source: nil},
		setVal:         &GeoPosCmdSetValMethod{source: nil},
		string:         &GeoPosCmdStringMethod{source: nil},
	}
}

func NewGeoPosCmdClassFrom(source *v9src.GeoPosCmd) data.ClassStmt {
	return &GeoPosCmdClass{
		source:         source,
		setFirstKeyPos: &GeoPosCmdSetFirstKeyPosMethod{source: source},
		val:            &GeoPosCmdValMethod{source: source},
		name:           &GeoPosCmdNameMethod{source: source},
		setErr:         &GeoPosCmdSetErrMethod{source: source},
		setVal:         &GeoPosCmdSetValMethod{source: source},
		result:         &GeoPosCmdResultMethod{source: source},
		string:         &GeoPosCmdStringMethod{source: source},
		args:           &GeoPosCmdArgsMethod{source: source},
		err:            &GeoPosCmdErrMethod{source: source},
		fullName:       &GeoPosCmdFullNameMethod{source: source},
	}
}

type GeoPosCmdClass struct {
	node.Node
	source         *v9src.GeoPosCmd
	args           data.Method
	setErr         data.Method
	setVal         data.Method
	val            data.Method
	fullName       data.Method
	name           data.Method
	result         data.Method
	setFirstKeyPos data.Method
	err            data.Method
	string         data.Method
}

func (s *GeoPosCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewGeoPosCmdClassFrom(&v9src.GeoPosCmd{}), ctx.CreateBaseContext()), nil
}

func (s *GeoPosCmdClass) GetName() string         { return "redis\\GeoPosCmd" }
func (s *GeoPosCmdClass) GetExtend() *string      { return nil }
func (s *GeoPosCmdClass) GetImplements() []string { return nil }
func (s *GeoPosCmdClass) AsString() string        { return "GeoPosCmd{}" }
func (s *GeoPosCmdClass) GetSource() any          { return s.source }
func (s *GeoPosCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "result":
		return s.result, true
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	case "setErr":
		return s.setErr, true
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	}
	return nil, false
}

func (s *GeoPosCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.name,
		s.string,
		s.result,
		s.setErr,
		s.fullName,
		s.setFirstKeyPos,
		s.setVal,
		s.val,
		s.args,
		s.err,
	}
}

func (s *GeoPosCmdClass) GetConstruct() data.Method { return nil }

func (s *GeoPosCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *GeoPosCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *GeoPosCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
