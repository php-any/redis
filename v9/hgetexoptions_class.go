package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewHGetEXOptionsClass() data.ClassStmt {
	return &HGetEXOptionsClass{
		source: nil,
	}
}

func NewHGetEXOptionsClassFrom(source *v9src.HGetEXOptions) data.ClassStmt {
	return &HGetEXOptionsClass{
		source: source,
	}
}

type HGetEXOptionsClass struct {
	node.Node
	source *v9src.HGetEXOptions
}

func (s *HGetEXOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewHGetEXOptionsClassFrom(&v9src.HGetEXOptions{}), ctx.CreateBaseContext()), nil
}

func (s *HGetEXOptionsClass) GetName() string         { return "redis\\HGetEXOptions" }
func (s *HGetEXOptionsClass) GetExtend() *string      { return nil }
func (s *HGetEXOptionsClass) GetImplements() []string { return nil }
func (s *HGetEXOptionsClass) AsString() string        { return "HGetEXOptions{}" }
func (s *HGetEXOptionsClass) GetSource() any          { return s.source }
func (s *HGetEXOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *HGetEXOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *HGetEXOptionsClass) GetConstruct() data.Method { return nil }

func (s *HGetEXOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "ExpirationType":
		return node.NewProperty(nil, "ExpirationType", "public", true, data.NewAnyValue(s.source.ExpirationType)), true
	case "ExpirationVal":
		return node.NewProperty(nil, "ExpirationVal", "public", true, data.NewAnyValue(s.source.ExpirationVal)), true
	}
	return nil, false
}

func (s *HGetEXOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"ExpirationType": node.NewProperty(nil, "ExpirationType", "public", true, data.NewAnyValue(nil)),
		"ExpirationVal":  node.NewProperty(nil, "ExpirationVal", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *HGetEXOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "ExpirationType":
		val, err := utils.Convert[v9src.HGetEXExpirationType](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ExpirationType = val
		return nil
	case "ExpirationVal":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ExpirationVal = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
