package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTVectorArgsClass() data.ClassStmt {
	return &FTVectorArgsClass{
		source: nil,
	}
}

func NewFTVectorArgsClassFrom(source *v9src.FTVectorArgs) data.ClassStmt {
	return &FTVectorArgsClass{
		source: source,
	}
}

type FTVectorArgsClass struct {
	node.Node
	source *v9src.FTVectorArgs
}

func (s *FTVectorArgsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTVectorArgsClassFrom(&v9src.FTVectorArgs{}), ctx.CreateBaseContext()), nil
}

func (s *FTVectorArgsClass) GetName() string         { return "redis\\FTVectorArgs" }
func (s *FTVectorArgsClass) GetExtend() *string      { return nil }
func (s *FTVectorArgsClass) GetImplements() []string { return nil }
func (s *FTVectorArgsClass) AsString() string        { return "FTVectorArgs{}" }
func (s *FTVectorArgsClass) GetSource() any          { return s.source }
func (s *FTVectorArgsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTVectorArgsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTVectorArgsClass) GetConstruct() data.Method { return nil }

func (s *FTVectorArgsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "FlatOptions":
		return node.NewProperty(nil, "FlatOptions", "public", true, data.NewAnyValue(s.source.FlatOptions)), true
	case "HNSWOptions":
		return node.NewProperty(nil, "HNSWOptions", "public", true, data.NewAnyValue(s.source.HNSWOptions)), true
	case "VamanaOptions":
		return node.NewProperty(nil, "VamanaOptions", "public", true, data.NewAnyValue(s.source.VamanaOptions)), true
	}
	return nil, false
}

func (s *FTVectorArgsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"FlatOptions":   node.NewProperty(nil, "FlatOptions", "public", true, data.NewAnyValue(nil)),
		"HNSWOptions":   node.NewProperty(nil, "HNSWOptions", "public", true, data.NewAnyValue(nil)),
		"VamanaOptions": node.NewProperty(nil, "VamanaOptions", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTVectorArgsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "FlatOptions":
		val, err := utils.Convert[v9src.FTFlatOptions](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		converted := new(v9src.FTFlatOptions)
		*converted = val
		s.source.FlatOptions = converted
		return nil
	case "HNSWOptions":
		val, err := utils.Convert[v9src.FTHNSWOptions](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		converted := new(v9src.FTHNSWOptions)
		*converted = val
		s.source.HNSWOptions = converted
		return nil
	case "VamanaOptions":
		val, err := utils.Convert[v9src.FTVamanaOptions](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		converted := new(v9src.FTVamanaOptions)
		*converted = val
		s.source.VamanaOptions = converted
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
