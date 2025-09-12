package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTInfoResultClass() data.ClassStmt {
	return &FTInfoResultClass{
		source: nil,
	}
}

func NewFTInfoResultClassFrom(source *v9src.FTInfoResult) data.ClassStmt {
	return &FTInfoResultClass{
		source: source,
	}
}

type FTInfoResultClass struct {
	node.Node
	source *v9src.FTInfoResult
}

func (s *FTInfoResultClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTInfoResultClassFrom(&v9src.FTInfoResult{}), ctx.CreateBaseContext()), nil
}

func (s *FTInfoResultClass) GetName() string         { return "redis\\FTInfoResult" }
func (s *FTInfoResultClass) GetExtend() *string      { return nil }
func (s *FTInfoResultClass) GetImplements() []string { return nil }
func (s *FTInfoResultClass) AsString() string        { return "FTInfoResult{}" }
func (s *FTInfoResultClass) GetSource() any          { return s.source }
func (s *FTInfoResultClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTInfoResultClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTInfoResultClass) GetConstruct() data.Method { return nil }

func (s *FTInfoResultClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "IndexErrors":
		return node.NewProperty(nil, "IndexErrors", "public", true, data.NewAnyValue(s.source.IndexErrors)), true
	case "Attributes":
		return node.NewProperty(nil, "Attributes", "public", true, data.NewAnyValue(s.source.Attributes)), true
	case "BytesPerRecordAvg":
		return node.NewProperty(nil, "BytesPerRecordAvg", "public", true, data.NewAnyValue(s.source.BytesPerRecordAvg)), true
	case "Cleaning":
		return node.NewProperty(nil, "Cleaning", "public", true, data.NewAnyValue(s.source.Cleaning)), true
	case "CursorStats":
		return node.NewProperty(nil, "CursorStats", "public", true, data.NewAnyValue(s.source.CursorStats)), true
	case "DialectStats":
		return node.NewProperty(nil, "DialectStats", "public", true, data.NewAnyValue(s.source.DialectStats)), true
	case "DocTableSizeMB":
		return node.NewProperty(nil, "DocTableSizeMB", "public", true, data.NewAnyValue(s.source.DocTableSizeMB)), true
	case "FieldStatistics":
		return node.NewProperty(nil, "FieldStatistics", "public", true, data.NewAnyValue(s.source.FieldStatistics)), true
	case "GCStats":
		return node.NewProperty(nil, "GCStats", "public", true, data.NewAnyValue(s.source.GCStats)), true
	case "GeoshapesSzMB":
		return node.NewProperty(nil, "GeoshapesSzMB", "public", true, data.NewAnyValue(s.source.GeoshapesSzMB)), true
	case "HashIndexingFailures":
		return node.NewProperty(nil, "HashIndexingFailures", "public", true, data.NewAnyValue(s.source.HashIndexingFailures)), true
	case "IndexDefinition":
		return node.NewProperty(nil, "IndexDefinition", "public", true, data.NewAnyValue(s.source.IndexDefinition)), true
	case "IndexName":
		return node.NewProperty(nil, "IndexName", "public", true, data.NewAnyValue(s.source.IndexName)), true
	case "IndexOptions":
		return node.NewProperty(nil, "IndexOptions", "public", true, data.NewAnyValue(s.source.IndexOptions)), true
	case "Indexing":
		return node.NewProperty(nil, "Indexing", "public", true, data.NewAnyValue(s.source.Indexing)), true
	case "InvertedSzMB":
		return node.NewProperty(nil, "InvertedSzMB", "public", true, data.NewAnyValue(s.source.InvertedSzMB)), true
	case "KeyTableSizeMB":
		return node.NewProperty(nil, "KeyTableSizeMB", "public", true, data.NewAnyValue(s.source.KeyTableSizeMB)), true
	case "MaxDocID":
		return node.NewProperty(nil, "MaxDocID", "public", true, data.NewAnyValue(s.source.MaxDocID)), true
	case "NumDocs":
		return node.NewProperty(nil, "NumDocs", "public", true, data.NewAnyValue(s.source.NumDocs)), true
	case "NumRecords":
		return node.NewProperty(nil, "NumRecords", "public", true, data.NewAnyValue(s.source.NumRecords)), true
	case "NumTerms":
		return node.NewProperty(nil, "NumTerms", "public", true, data.NewAnyValue(s.source.NumTerms)), true
	case "NumberOfUses":
		return node.NewProperty(nil, "NumberOfUses", "public", true, data.NewAnyValue(s.source.NumberOfUses)), true
	case "OffsetBitsPerRecordAvg":
		return node.NewProperty(nil, "OffsetBitsPerRecordAvg", "public", true, data.NewAnyValue(s.source.OffsetBitsPerRecordAvg)), true
	case "OffsetVectorsSzMB":
		return node.NewProperty(nil, "OffsetVectorsSzMB", "public", true, data.NewAnyValue(s.source.OffsetVectorsSzMB)), true
	case "OffsetsPerTermAvg":
		return node.NewProperty(nil, "OffsetsPerTermAvg", "public", true, data.NewAnyValue(s.source.OffsetsPerTermAvg)), true
	case "PercentIndexed":
		return node.NewProperty(nil, "PercentIndexed", "public", true, data.NewAnyValue(s.source.PercentIndexed)), true
	case "RecordsPerDocAvg":
		return node.NewProperty(nil, "RecordsPerDocAvg", "public", true, data.NewAnyValue(s.source.RecordsPerDocAvg)), true
	case "SortableValuesSizeMB":
		return node.NewProperty(nil, "SortableValuesSizeMB", "public", true, data.NewAnyValue(s.source.SortableValuesSizeMB)), true
	case "TagOverheadSzMB":
		return node.NewProperty(nil, "TagOverheadSzMB", "public", true, data.NewAnyValue(s.source.TagOverheadSzMB)), true
	case "TextOverheadSzMB":
		return node.NewProperty(nil, "TextOverheadSzMB", "public", true, data.NewAnyValue(s.source.TextOverheadSzMB)), true
	case "TotalIndexMemorySzMB":
		return node.NewProperty(nil, "TotalIndexMemorySzMB", "public", true, data.NewAnyValue(s.source.TotalIndexMemorySzMB)), true
	case "TotalIndexingTime":
		return node.NewProperty(nil, "TotalIndexingTime", "public", true, data.NewAnyValue(s.source.TotalIndexingTime)), true
	case "TotalInvertedIndexBlocks":
		return node.NewProperty(nil, "TotalInvertedIndexBlocks", "public", true, data.NewAnyValue(s.source.TotalInvertedIndexBlocks)), true
	case "VectorIndexSzMB":
		return node.NewProperty(nil, "VectorIndexSzMB", "public", true, data.NewAnyValue(s.source.VectorIndexSzMB)), true
	}
	return nil, false
}

func (s *FTInfoResultClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"IndexErrors":              node.NewProperty(nil, "IndexErrors", "public", true, data.NewAnyValue(nil)),
		"Attributes":               node.NewProperty(nil, "Attributes", "public", true, data.NewAnyValue(nil)),
		"BytesPerRecordAvg":        node.NewProperty(nil, "BytesPerRecordAvg", "public", true, data.NewAnyValue(nil)),
		"Cleaning":                 node.NewProperty(nil, "Cleaning", "public", true, data.NewAnyValue(nil)),
		"CursorStats":              node.NewProperty(nil, "CursorStats", "public", true, data.NewAnyValue(nil)),
		"DialectStats":             node.NewProperty(nil, "DialectStats", "public", true, data.NewAnyValue(nil)),
		"DocTableSizeMB":           node.NewProperty(nil, "DocTableSizeMB", "public", true, data.NewAnyValue(nil)),
		"FieldStatistics":          node.NewProperty(nil, "FieldStatistics", "public", true, data.NewAnyValue(nil)),
		"GCStats":                  node.NewProperty(nil, "GCStats", "public", true, data.NewAnyValue(nil)),
		"GeoshapesSzMB":            node.NewProperty(nil, "GeoshapesSzMB", "public", true, data.NewAnyValue(nil)),
		"HashIndexingFailures":     node.NewProperty(nil, "HashIndexingFailures", "public", true, data.NewAnyValue(nil)),
		"IndexDefinition":          node.NewProperty(nil, "IndexDefinition", "public", true, data.NewAnyValue(nil)),
		"IndexName":                node.NewProperty(nil, "IndexName", "public", true, data.NewAnyValue(nil)),
		"IndexOptions":             node.NewProperty(nil, "IndexOptions", "public", true, data.NewAnyValue(nil)),
		"Indexing":                 node.NewProperty(nil, "Indexing", "public", true, data.NewAnyValue(nil)),
		"InvertedSzMB":             node.NewProperty(nil, "InvertedSzMB", "public", true, data.NewAnyValue(nil)),
		"KeyTableSizeMB":           node.NewProperty(nil, "KeyTableSizeMB", "public", true, data.NewAnyValue(nil)),
		"MaxDocID":                 node.NewProperty(nil, "MaxDocID", "public", true, data.NewAnyValue(nil)),
		"NumDocs":                  node.NewProperty(nil, "NumDocs", "public", true, data.NewAnyValue(nil)),
		"NumRecords":               node.NewProperty(nil, "NumRecords", "public", true, data.NewAnyValue(nil)),
		"NumTerms":                 node.NewProperty(nil, "NumTerms", "public", true, data.NewAnyValue(nil)),
		"NumberOfUses":             node.NewProperty(nil, "NumberOfUses", "public", true, data.NewAnyValue(nil)),
		"OffsetBitsPerRecordAvg":   node.NewProperty(nil, "OffsetBitsPerRecordAvg", "public", true, data.NewAnyValue(nil)),
		"OffsetVectorsSzMB":        node.NewProperty(nil, "OffsetVectorsSzMB", "public", true, data.NewAnyValue(nil)),
		"OffsetsPerTermAvg":        node.NewProperty(nil, "OffsetsPerTermAvg", "public", true, data.NewAnyValue(nil)),
		"PercentIndexed":           node.NewProperty(nil, "PercentIndexed", "public", true, data.NewAnyValue(nil)),
		"RecordsPerDocAvg":         node.NewProperty(nil, "RecordsPerDocAvg", "public", true, data.NewAnyValue(nil)),
		"SortableValuesSizeMB":     node.NewProperty(nil, "SortableValuesSizeMB", "public", true, data.NewAnyValue(nil)),
		"TagOverheadSzMB":          node.NewProperty(nil, "TagOverheadSzMB", "public", true, data.NewAnyValue(nil)),
		"TextOverheadSzMB":         node.NewProperty(nil, "TextOverheadSzMB", "public", true, data.NewAnyValue(nil)),
		"TotalIndexMemorySzMB":     node.NewProperty(nil, "TotalIndexMemorySzMB", "public", true, data.NewAnyValue(nil)),
		"TotalIndexingTime":        node.NewProperty(nil, "TotalIndexingTime", "public", true, data.NewAnyValue(nil)),
		"TotalInvertedIndexBlocks": node.NewProperty(nil, "TotalInvertedIndexBlocks", "public", true, data.NewAnyValue(nil)),
		"VectorIndexSzMB":          node.NewProperty(nil, "VectorIndexSzMB", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTInfoResultClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "IndexErrors":
		val, err := utils.Convert[v9src.IndexErrors](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.IndexErrors = val
		return nil
	case "Attributes":
		val, err := utils.Convert[[]v9src.FTAttribute](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Attributes = val
		return nil
	case "BytesPerRecordAvg":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.BytesPerRecordAvg = val
		return nil
	case "Cleaning":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Cleaning = val
		return nil
	case "CursorStats":
		val, err := utils.Convert[v9src.CursorStats](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.CursorStats = val
		return nil
	case "DialectStats":
		val, err := utils.Convert[map[string]int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.DialectStats = val
		return nil
	case "DocTableSizeMB":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.DocTableSizeMB = val
		return nil
	case "FieldStatistics":
		val, err := utils.Convert[[]v9src.FieldStatistic](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.FieldStatistics = val
		return nil
	case "GCStats":
		val, err := utils.Convert[v9src.GCStats](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.GCStats = val
		return nil
	case "GeoshapesSzMB":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.GeoshapesSzMB = val
		return nil
	case "HashIndexingFailures":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.HashIndexingFailures = val
		return nil
	case "IndexDefinition":
		val, err := utils.Convert[v9src.IndexDefinition](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.IndexDefinition = val
		return nil
	case "IndexName":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.IndexName = val
		return nil
	case "IndexOptions":
		val, err := utils.Convert[[]string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.IndexOptions = val
		return nil
	case "Indexing":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Indexing = val
		return nil
	case "InvertedSzMB":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.InvertedSzMB = val
		return nil
	case "KeyTableSizeMB":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.KeyTableSizeMB = val
		return nil
	case "MaxDocID":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MaxDocID = val
		return nil
	case "NumDocs":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NumDocs = val
		return nil
	case "NumRecords":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NumRecords = val
		return nil
	case "NumTerms":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NumTerms = val
		return nil
	case "NumberOfUses":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NumberOfUses = val
		return nil
	case "OffsetBitsPerRecordAvg":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.OffsetBitsPerRecordAvg = val
		return nil
	case "OffsetVectorsSzMB":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.OffsetVectorsSzMB = val
		return nil
	case "OffsetsPerTermAvg":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.OffsetsPerTermAvg = val
		return nil
	case "PercentIndexed":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.PercentIndexed = val
		return nil
	case "RecordsPerDocAvg":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.RecordsPerDocAvg = val
		return nil
	case "SortableValuesSizeMB":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.SortableValuesSizeMB = val
		return nil
	case "TagOverheadSzMB":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.TagOverheadSzMB = val
		return nil
	case "TextOverheadSzMB":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.TextOverheadSzMB = val
		return nil
	case "TotalIndexMemorySzMB":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.TotalIndexMemorySzMB = val
		return nil
	case "TotalIndexingTime":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.TotalIndexingTime = val
		return nil
	case "TotalInvertedIndexBlocks":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.TotalInvertedIndexBlocks = val
		return nil
	case "VectorIndexSzMB":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.VectorIndexSzMB = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
