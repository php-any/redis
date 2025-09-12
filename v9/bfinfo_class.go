package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewBFInfoClass() data.ClassStmt {
	return &BFInfoClass{
		source: nil,
	}
}

func NewBFInfoClassFrom(source *v9src.BFInfo) data.ClassStmt {
	return &BFInfoClass{
		source: source,
	}
}

type BFInfoClass struct {
	node.Node
	source *v9src.BFInfo
}

func (s *BFInfoClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewBFInfoClassFrom(&v9src.BFInfo{}), ctx.CreateBaseContext()), nil
}

func (s *BFInfoClass) GetName() string         { return "redis\\BFInfo" }
func (s *BFInfoClass) GetExtend() *string      { return nil }
func (s *BFInfoClass) GetImplements() []string { return nil }
func (s *BFInfoClass) AsString() string        { return "BFInfo{}" }
func (s *BFInfoClass) GetSource() any          { return s.source }
func (s *BFInfoClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *BFInfoClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *BFInfoClass) GetConstruct() data.Method { return nil }

func (s *BFInfoClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Capacity":
		return node.NewProperty(nil, "Capacity", "public", true, data.NewAnyValue(s.source.Capacity)), true
	case "Size":
		return node.NewProperty(nil, "Size", "public", true, data.NewAnyValue(s.source.Size)), true
	case "Filters":
		return node.NewProperty(nil, "Filters", "public", true, data.NewAnyValue(s.source.Filters)), true
	case "ItemsInserted":
		return node.NewProperty(nil, "ItemsInserted", "public", true, data.NewAnyValue(s.source.ItemsInserted)), true
	case "ExpansionRate":
		return node.NewProperty(nil, "ExpansionRate", "public", true, data.NewAnyValue(s.source.ExpansionRate)), true
	}
	return nil, false
}

func (s *BFInfoClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Capacity":      node.NewProperty(nil, "Capacity", "public", true, data.NewAnyValue(nil)),
		"Size":          node.NewProperty(nil, "Size", "public", true, data.NewAnyValue(nil)),
		"Filters":       node.NewProperty(nil, "Filters", "public", true, data.NewAnyValue(nil)),
		"ItemsInserted": node.NewProperty(nil, "ItemsInserted", "public", true, data.NewAnyValue(nil)),
		"ExpansionRate": node.NewProperty(nil, "ExpansionRate", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *BFInfoClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Capacity":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Capacity = val
		return nil
	case "Size":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Size = val
		return nil
	case "Filters":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Filters = val
		return nil
	case "ItemsInserted":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ItemsInserted = val
		return nil
	case "ExpansionRate":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ExpansionRate = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
