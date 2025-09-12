package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXInfoStreamFullClass() data.ClassStmt {
	return &XInfoStreamFullClass{
		source: nil,
	}
}

func NewXInfoStreamFullClassFrom(source *v9src.XInfoStreamFull) data.ClassStmt {
	return &XInfoStreamFullClass{
		source: source,
	}
}

type XInfoStreamFullClass struct {
	node.Node
	source *v9src.XInfoStreamFull
}

func (s *XInfoStreamFullClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXInfoStreamFullClassFrom(&v9src.XInfoStreamFull{}), ctx.CreateBaseContext()), nil
}

func (s *XInfoStreamFullClass) GetName() string         { return "redis\\XInfoStreamFull" }
func (s *XInfoStreamFullClass) GetExtend() *string      { return nil }
func (s *XInfoStreamFullClass) GetImplements() []string { return nil }
func (s *XInfoStreamFullClass) AsString() string        { return "XInfoStreamFull{}" }
func (s *XInfoStreamFullClass) GetSource() any          { return s.source }
func (s *XInfoStreamFullClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *XInfoStreamFullClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *XInfoStreamFullClass) GetConstruct() data.Method { return nil }

func (s *XInfoStreamFullClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Length":
		return node.NewProperty(nil, "Length", "public", true, data.NewAnyValue(s.source.Length)), true
	case "RadixTreeKeys":
		return node.NewProperty(nil, "RadixTreeKeys", "public", true, data.NewAnyValue(s.source.RadixTreeKeys)), true
	case "RadixTreeNodes":
		return node.NewProperty(nil, "RadixTreeNodes", "public", true, data.NewAnyValue(s.source.RadixTreeNodes)), true
	case "LastGeneratedID":
		return node.NewProperty(nil, "LastGeneratedID", "public", true, data.NewAnyValue(s.source.LastGeneratedID)), true
	case "MaxDeletedEntryID":
		return node.NewProperty(nil, "MaxDeletedEntryID", "public", true, data.NewAnyValue(s.source.MaxDeletedEntryID)), true
	case "EntriesAdded":
		return node.NewProperty(nil, "EntriesAdded", "public", true, data.NewAnyValue(s.source.EntriesAdded)), true
	case "Entries":
		return node.NewProperty(nil, "Entries", "public", true, data.NewAnyValue(s.source.Entries)), true
	case "Groups":
		return node.NewProperty(nil, "Groups", "public", true, data.NewAnyValue(s.source.Groups)), true
	case "RecordedFirstEntryID":
		return node.NewProperty(nil, "RecordedFirstEntryID", "public", true, data.NewAnyValue(s.source.RecordedFirstEntryID)), true
	}
	return nil, false
}

func (s *XInfoStreamFullClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Length":               node.NewProperty(nil, "Length", "public", true, data.NewAnyValue(nil)),
		"RadixTreeKeys":        node.NewProperty(nil, "RadixTreeKeys", "public", true, data.NewAnyValue(nil)),
		"RadixTreeNodes":       node.NewProperty(nil, "RadixTreeNodes", "public", true, data.NewAnyValue(nil)),
		"LastGeneratedID":      node.NewProperty(nil, "LastGeneratedID", "public", true, data.NewAnyValue(nil)),
		"MaxDeletedEntryID":    node.NewProperty(nil, "MaxDeletedEntryID", "public", true, data.NewAnyValue(nil)),
		"EntriesAdded":         node.NewProperty(nil, "EntriesAdded", "public", true, data.NewAnyValue(nil)),
		"Entries":              node.NewProperty(nil, "Entries", "public", true, data.NewAnyValue(nil)),
		"Groups":               node.NewProperty(nil, "Groups", "public", true, data.NewAnyValue(nil)),
		"RecordedFirstEntryID": node.NewProperty(nil, "RecordedFirstEntryID", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *XInfoStreamFullClass) SetProperty(name string, value data.Value) data.Control {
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
	case "Entries":
		val, err := utils.Convert[[]v9src.XMessage](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Entries = val
		return nil
	case "Groups":
		val, err := utils.Convert[[]v9src.XInfoStreamGroup](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Groups = val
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
