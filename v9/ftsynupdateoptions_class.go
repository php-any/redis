package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTSynUpdateOptionsClass() data.ClassStmt {
	return &FTSynUpdateOptionsClass{
		source: nil,
	}
}

func NewFTSynUpdateOptionsClassFrom(source *v9src.FTSynUpdateOptions) data.ClassStmt {
	return &FTSynUpdateOptionsClass{
		source: source,
	}
}

type FTSynUpdateOptionsClass struct {
	node.Node
	source *v9src.FTSynUpdateOptions
}

func (s *FTSynUpdateOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTSynUpdateOptionsClassFrom(&v9src.FTSynUpdateOptions{}), ctx.CreateBaseContext()), nil
}

func (s *FTSynUpdateOptionsClass) GetName() string         { return "redis\\FTSynUpdateOptions" }
func (s *FTSynUpdateOptionsClass) GetExtend() *string      { return nil }
func (s *FTSynUpdateOptionsClass) GetImplements() []string { return nil }
func (s *FTSynUpdateOptionsClass) AsString() string        { return "FTSynUpdateOptions{}" }
func (s *FTSynUpdateOptionsClass) GetSource() any          { return s.source }
func (s *FTSynUpdateOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTSynUpdateOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTSynUpdateOptionsClass) GetConstruct() data.Method { return nil }

func (s *FTSynUpdateOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "SkipInitialScan":
		return node.NewProperty(nil, "SkipInitialScan", "public", true, data.NewAnyValue(s.source.SkipInitialScan)), true
	}
	return nil, false
}

func (s *FTSynUpdateOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"SkipInitialScan": node.NewProperty(nil, "SkipInitialScan", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTSynUpdateOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "SkipInitialScan":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.SkipInitialScan = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
