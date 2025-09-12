package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTDropIndexOptionsClass() data.ClassStmt {
	return &FTDropIndexOptionsClass{
		source: nil,
	}
}

func NewFTDropIndexOptionsClassFrom(source *v9src.FTDropIndexOptions) data.ClassStmt {
	return &FTDropIndexOptionsClass{
		source: source,
	}
}

type FTDropIndexOptionsClass struct {
	node.Node
	source *v9src.FTDropIndexOptions
}

func (s *FTDropIndexOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTDropIndexOptionsClassFrom(&v9src.FTDropIndexOptions{}), ctx.CreateBaseContext()), nil
}

func (s *FTDropIndexOptionsClass) GetName() string         { return "redis\\FTDropIndexOptions" }
func (s *FTDropIndexOptionsClass) GetExtend() *string      { return nil }
func (s *FTDropIndexOptionsClass) GetImplements() []string { return nil }
func (s *FTDropIndexOptionsClass) AsString() string        { return "FTDropIndexOptions{}" }
func (s *FTDropIndexOptionsClass) GetSource() any          { return s.source }
func (s *FTDropIndexOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTDropIndexOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTDropIndexOptionsClass) GetConstruct() data.Method { return nil }

func (s *FTDropIndexOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "DeleteDocs":
		return node.NewProperty(nil, "DeleteDocs", "public", true, data.NewAnyValue(s.source.DeleteDocs)), true
	}
	return nil, false
}

func (s *FTDropIndexOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"DeleteDocs": node.NewProperty(nil, "DeleteDocs", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTDropIndexOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "DeleteDocs":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.DeleteDocs = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
