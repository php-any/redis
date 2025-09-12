package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewCFInfoClass() data.ClassStmt {
	return &CFInfoClass{
		source: nil,
	}
}

func NewCFInfoClassFrom(source *v9src.CFInfo) data.ClassStmt {
	return &CFInfoClass{
		source: source,
	}
}

type CFInfoClass struct {
	node.Node
	source *v9src.CFInfo
}

func (s *CFInfoClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewCFInfoClassFrom(&v9src.CFInfo{}), ctx.CreateBaseContext()), nil
}

func (s *CFInfoClass) GetName() string         { return "redis\\CFInfo" }
func (s *CFInfoClass) GetExtend() *string      { return nil }
func (s *CFInfoClass) GetImplements() []string { return nil }
func (s *CFInfoClass) AsString() string        { return "CFInfo{}" }
func (s *CFInfoClass) GetSource() any          { return s.source }
func (s *CFInfoClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *CFInfoClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *CFInfoClass) GetConstruct() data.Method { return nil }

func (s *CFInfoClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Size":
		return node.NewProperty(nil, "Size", "public", true, data.NewAnyValue(s.source.Size)), true
	case "NumBuckets":
		return node.NewProperty(nil, "NumBuckets", "public", true, data.NewAnyValue(s.source.NumBuckets)), true
	case "NumFilters":
		return node.NewProperty(nil, "NumFilters", "public", true, data.NewAnyValue(s.source.NumFilters)), true
	case "NumItemsInserted":
		return node.NewProperty(nil, "NumItemsInserted", "public", true, data.NewAnyValue(s.source.NumItemsInserted)), true
	case "NumItemsDeleted":
		return node.NewProperty(nil, "NumItemsDeleted", "public", true, data.NewAnyValue(s.source.NumItemsDeleted)), true
	case "BucketSize":
		return node.NewProperty(nil, "BucketSize", "public", true, data.NewAnyValue(s.source.BucketSize)), true
	case "ExpansionRate":
		return node.NewProperty(nil, "ExpansionRate", "public", true, data.NewAnyValue(s.source.ExpansionRate)), true
	case "MaxIteration":
		return node.NewProperty(nil, "MaxIteration", "public", true, data.NewAnyValue(s.source.MaxIteration)), true
	}
	return nil, false
}

func (s *CFInfoClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Size":             node.NewProperty(nil, "Size", "public", true, data.NewAnyValue(nil)),
		"NumBuckets":       node.NewProperty(nil, "NumBuckets", "public", true, data.NewAnyValue(nil)),
		"NumFilters":       node.NewProperty(nil, "NumFilters", "public", true, data.NewAnyValue(nil)),
		"NumItemsInserted": node.NewProperty(nil, "NumItemsInserted", "public", true, data.NewAnyValue(nil)),
		"NumItemsDeleted":  node.NewProperty(nil, "NumItemsDeleted", "public", true, data.NewAnyValue(nil)),
		"BucketSize":       node.NewProperty(nil, "BucketSize", "public", true, data.NewAnyValue(nil)),
		"ExpansionRate":    node.NewProperty(nil, "ExpansionRate", "public", true, data.NewAnyValue(nil)),
		"MaxIteration":     node.NewProperty(nil, "MaxIteration", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *CFInfoClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Size":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Size = val
		return nil
	case "NumBuckets":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NumBuckets = val
		return nil
	case "NumFilters":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NumFilters = val
		return nil
	case "NumItemsInserted":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NumItemsInserted = val
		return nil
	case "NumItemsDeleted":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NumItemsDeleted = val
		return nil
	case "BucketSize":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.BucketSize = val
		return nil
	case "ExpansionRate":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ExpansionRate = val
		return nil
	case "MaxIteration":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MaxIteration = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
