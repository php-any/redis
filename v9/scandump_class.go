package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewScanDumpClass() data.ClassStmt {
	return &ScanDumpClass{
		source: nil,
	}
}

func NewScanDumpClassFrom(source *v9src.ScanDump) data.ClassStmt {
	return &ScanDumpClass{
		source: source,
	}
}

type ScanDumpClass struct {
	node.Node
	source *v9src.ScanDump
}

func (s *ScanDumpClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewScanDumpClassFrom(&v9src.ScanDump{}), ctx.CreateBaseContext()), nil
}

func (s *ScanDumpClass) GetName() string         { return "redis\\ScanDump" }
func (s *ScanDumpClass) GetExtend() *string      { return nil }
func (s *ScanDumpClass) GetImplements() []string { return nil }
func (s *ScanDumpClass) AsString() string        { return "ScanDump{}" }
func (s *ScanDumpClass) GetSource() any          { return s.source }
func (s *ScanDumpClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *ScanDumpClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *ScanDumpClass) GetConstruct() data.Method { return nil }

func (s *ScanDumpClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Iter":
		return node.NewProperty(nil, "Iter", "public", true, data.NewAnyValue(s.source.Iter)), true
	case "Data":
		return node.NewProperty(nil, "Data", "public", true, data.NewAnyValue(s.source.Data)), true
	}
	return nil, false
}

func (s *ScanDumpClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Iter": node.NewProperty(nil, "Iter", "public", true, data.NewAnyValue(nil)),
		"Data": node.NewProperty(nil, "Data", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *ScanDumpClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Iter":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Iter = val
		return nil
	case "Data":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Data = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
