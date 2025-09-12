package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewCMSInfoClass() data.ClassStmt {
	return &CMSInfoClass{
		source: nil,
	}
}

func NewCMSInfoClassFrom(source *v9src.CMSInfo) data.ClassStmt {
	return &CMSInfoClass{
		source: source,
	}
}

type CMSInfoClass struct {
	node.Node
	source *v9src.CMSInfo
}

func (s *CMSInfoClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewCMSInfoClassFrom(&v9src.CMSInfo{}), ctx.CreateBaseContext()), nil
}

func (s *CMSInfoClass) GetName() string         { return "redis\\CMSInfo" }
func (s *CMSInfoClass) GetExtend() *string      { return nil }
func (s *CMSInfoClass) GetImplements() []string { return nil }
func (s *CMSInfoClass) AsString() string        { return "CMSInfo{}" }
func (s *CMSInfoClass) GetSource() any          { return s.source }
func (s *CMSInfoClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *CMSInfoClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *CMSInfoClass) GetConstruct() data.Method { return nil }

func (s *CMSInfoClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Width":
		return node.NewProperty(nil, "Width", "public", true, data.NewAnyValue(s.source.Width)), true
	case "Depth":
		return node.NewProperty(nil, "Depth", "public", true, data.NewAnyValue(s.source.Depth)), true
	case "Count":
		return node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(s.source.Count)), true
	}
	return nil, false
}

func (s *CMSInfoClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Width": node.NewProperty(nil, "Width", "public", true, data.NewAnyValue(nil)),
		"Depth": node.NewProperty(nil, "Depth", "public", true, data.NewAnyValue(nil)),
		"Count": node.NewProperty(nil, "Count", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *CMSInfoClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Width":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Width = val
		return nil
	case "Depth":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Depth = val
		return nil
	case "Count":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Count = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
