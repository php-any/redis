package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXInfoStreamClass() data.ClassStmt {
	return &XInfoStreamClass{
		source: nil,
	}
}

func NewXInfoStreamClassFrom(source *v9src.XInfoStream) data.ClassStmt {
	return &XInfoStreamClass{
		source: source,
	}
}

type XInfoStreamClass struct {
	node.Node
	source *v9src.XInfoStream
}

func (s *XInfoStreamClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXInfoStreamClassFrom(&v9src.XInfoStream{}), ctx.CreateBaseContext()), nil
}

func (s *XInfoStreamClass) GetName() string         { return "redis\\XInfoStream" }
func (s *XInfoStreamClass) GetExtend() *string      { return nil }
func (s *XInfoStreamClass) GetImplements() []string { return nil }
func (s *XInfoStreamClass) AsString() string        { return "XInfoStream{}" }
func (s *XInfoStreamClass) GetSource() any          { return s.source }
func (s *XInfoStreamClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *XInfoStreamClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *XInfoStreamClass) GetConstruct() data.Method { return nil }

func (s *XInfoStreamClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Length":
		return node.NewProperty(nil, "Length", "public", true, data.NewAnyValue(s.source.Length)), true
	case "RadixTreeKeys":
		return node.NewProperty(nil, "RadixTreeKeys", "public", true, data.NewAnyValue(s.source.RadixTreeKeys)), true
	case "RadixTreeNodes":
		return node.NewProperty(nil, "RadixTreeNodes", "public", true, data.NewAnyValue(s.source.RadixTreeNodes)), true
	case "Groups":
		return node.NewProperty(nil, "Groups", "public", true, data.NewAnyValue(s.source.Groups)), true
	case "LastGeneratedID":
		return node.NewProperty(nil, "LastGeneratedID", "public", true, data.NewAnyValue(s.source.LastGeneratedID)), true
	case "MaxDeletedEntryID":
		return node.NewProperty(nil, "MaxDeletedEntryID", "public", true, data.NewAnyValue(s.source.MaxDeletedEntryID)), true
	case "EntriesAdded":
		return node.NewProperty(nil, "EntriesAdded", "public", true, data.NewAnyValue(s.source.EntriesAdded)), true
	case "FirstEntry":
		return node.NewProperty(nil, "FirstEntry", "public", true, data.NewAnyValue(s.source.FirstEntry)), true
	case "LastEntry":
		return node.NewProperty(nil, "LastEntry", "public", true, data.NewAnyValue(s.source.LastEntry)), true
	case "RecordedFirstEntryID":
		return node.NewProperty(nil, "RecordedFirstEntryID", "public", true, data.NewAnyValue(s.source.RecordedFirstEntryID)), true
	}
	return nil, false
}

func (s *XInfoStreamClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Length":               node.NewProperty(nil, "Length", "public", true, data.NewAnyValue(nil)),
		"RadixTreeKeys":        node.NewProperty(nil, "RadixTreeKeys", "public", true, data.NewAnyValue(nil)),
		"RadixTreeNodes":       node.NewProperty(nil, "RadixTreeNodes", "public", true, data.NewAnyValue(nil)),
		"Groups":               node.NewProperty(nil, "Groups", "public", true, data.NewAnyValue(nil)),
		"LastGeneratedID":      node.NewProperty(nil, "LastGeneratedID", "public", true, data.NewAnyValue(nil)),
		"MaxDeletedEntryID":    node.NewProperty(nil, "MaxDeletedEntryID", "public", true, data.NewAnyValue(nil)),
		"EntriesAdded":         node.NewProperty(nil, "EntriesAdded", "public", true, data.NewAnyValue(nil)),
		"FirstEntry":           node.NewProperty(nil, "FirstEntry", "public", true, data.NewAnyValue(nil)),
		"LastEntry":            node.NewProperty(nil, "LastEntry", "public", true, data.NewAnyValue(nil)),
		"RecordedFirstEntryID": node.NewProperty(nil, "RecordedFirstEntryID", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *XInfoStreamClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Length":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Length = val
		return nil
	case "RadixTreeKeys":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.RadixTreeKeys = val
		return nil
	case "RadixTreeNodes":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.RadixTreeNodes = val
		return nil
	case "Groups":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Groups = val
		return nil
	case "LastGeneratedID":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.LastGeneratedID = val
		return nil
	case "MaxDeletedEntryID":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MaxDeletedEntryID = val
		return nil
	case "EntriesAdded":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.EntriesAdded = val
		return nil
	case "FirstEntry":
		val, err := utils.Convert[v9src.XMessage](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.FirstEntry = val
		return nil
	case "LastEntry":
		val, err := utils.Convert[v9src.XMessage](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.LastEntry = val
		return nil
	case "RecordedFirstEntryID":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.RecordedFirstEntryID = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
