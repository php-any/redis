package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewHSetEXOptionsClass() data.ClassStmt {
	return &HSetEXOptionsClass{
		source: nil,
	}
}

func NewHSetEXOptionsClassFrom(source *v9src.HSetEXOptions) data.ClassStmt {
	return &HSetEXOptionsClass{
		source: source,
	}
}

type HSetEXOptionsClass struct {
	node.Node
	source *v9src.HSetEXOptions
}

func (s *HSetEXOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewHSetEXOptionsClassFrom(&v9src.HSetEXOptions{}), ctx.CreateBaseContext()), nil
}

func (s *HSetEXOptionsClass) GetName() string         { return "redis\\HSetEXOptions" }
func (s *HSetEXOptionsClass) GetExtend() *string      { return nil }
func (s *HSetEXOptionsClass) GetImplements() []string { return nil }
func (s *HSetEXOptionsClass) AsString() string        { return "HSetEXOptions{}" }
func (s *HSetEXOptionsClass) GetSource() any          { return s.source }
func (s *HSetEXOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *HSetEXOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *HSetEXOptionsClass) GetConstruct() data.Method { return nil }

func (s *HSetEXOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Condition":
		return node.NewProperty(nil, "Condition", "public", true, data.NewAnyValue(s.source.Condition)), true
	case "ExpirationType":
		return node.NewProperty(nil, "ExpirationType", "public", true, data.NewAnyValue(s.source.ExpirationType)), true
	case "ExpirationVal":
		return node.NewProperty(nil, "ExpirationVal", "public", true, data.NewAnyValue(s.source.ExpirationVal)), true
	}
	return nil, false
}

func (s *HSetEXOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Condition":      node.NewProperty(nil, "Condition", "public", true, data.NewAnyValue(nil)),
		"ExpirationType": node.NewProperty(nil, "ExpirationType", "public", true, data.NewAnyValue(nil)),
		"ExpirationVal":  node.NewProperty(nil, "ExpirationVal", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *HSetEXOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Condition":
		val, err := utils.Convert[v9src.HSetEXCondition](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Condition = val
		return nil
	case "ExpirationType":
		val, err := utils.Convert[v9src.HSetEXExpirationType](value)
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
