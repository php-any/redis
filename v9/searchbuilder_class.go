package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewSearchBuilderClass() data.ClassStmt {
	return &SearchBuilderClass{
		source:          nil,
		filter:          &SearchBuilderFilterMethod{source: nil},
		noStopWords:     &SearchBuilderNoStopWordsMethod{source: nil},
		timeout:         &SearchBuilderTimeoutMethod{source: nil},
		run:             &SearchBuilderRunMethod{source: nil},
		limit:           &SearchBuilderLimitMethod{source: nil},
		verbatim:        &SearchBuilderVerbatimMethod{source: nil},
		noContent:       &SearchBuilderNoContentMethod{source: nil},
		explainScore:    &SearchBuilderExplainScoreMethod{source: nil},
		inFields:        &SearchBuilderInFieldsMethod{source: nil},
		payload:         &SearchBuilderPayloadMethod{source: nil},
		countOnly:       &SearchBuilderCountOnlyMethod{source: nil},
		inKeys:          &SearchBuilderInKeysMethod{source: nil},
		withSortByCount: &SearchBuilderWithSortByCountMethod{source: nil},
		sortBy:          &SearchBuilderSortByMethod{source: nil},
		dialect:         &SearchBuilderDialectMethod{source: nil},
		inOrder:         &SearchBuilderInOrderMethod{source: nil},
		returnAs:        &SearchBuilderReturnAsMethod{source: nil},
		scorer:          &SearchBuilderScorerMethod{source: nil},
		returnFields:    &SearchBuilderReturnFieldsMethod{source: nil},
		slop:            &SearchBuilderSlopMethod{source: nil},
		withSortKeys:    &SearchBuilderWithSortKeysMethod{source: nil},
		expander:        &SearchBuilderExpanderMethod{source: nil},
		geoFilter:       &SearchBuilderGeoFilterMethod{source: nil},
		param:           &SearchBuilderParamMethod{source: nil},
		withScores:      &SearchBuilderWithScoresMethod{source: nil},
		language:        &SearchBuilderLanguageMethod{source: nil},
		paramsMap:       &SearchBuilderParamsMapMethod{source: nil},
		withPayloads:    &SearchBuilderWithPayloadsMethod{source: nil},
	}
}

func NewSearchBuilderClassFrom(source *v9src.SearchBuilder) data.ClassStmt {
	return &SearchBuilderClass{
		source:          source,
		withScores:      &SearchBuilderWithScoresMethod{source: source},
		expander:        &SearchBuilderExpanderMethod{source: source},
		payload:         &SearchBuilderPayloadMethod{source: source},
		returnAs:        &SearchBuilderReturnAsMethod{source: source},
		slop:            &SearchBuilderSlopMethod{source: source},
		param:           &SearchBuilderParamMethod{source: source},
		returnFields:    &SearchBuilderReturnFieldsMethod{source: source},
		verbatim:        &SearchBuilderVerbatimMethod{source: source},
		noStopWords:     &SearchBuilderNoStopWordsMethod{source: source},
		explainScore:    &SearchBuilderExplainScoreMethod{source: source},
		inKeys:          &SearchBuilderInKeysMethod{source: source},
		language:        &SearchBuilderLanguageMethod{source: source},
		limit:           &SearchBuilderLimitMethod{source: source},
		dialect:         &SearchBuilderDialectMethod{source: source},
		run:             &SearchBuilderRunMethod{source: source},
		countOnly:       &SearchBuilderCountOnlyMethod{source: source},
		geoFilter:       &SearchBuilderGeoFilterMethod{source: source},
		withSortByCount: &SearchBuilderWithSortByCountMethod{source: source},
		withPayloads:    &SearchBuilderWithPayloadsMethod{source: source},
		inFields:        &SearchBuilderInFieldsMethod{source: source},
		noContent:       &SearchBuilderNoContentMethod{source: source},
		sortBy:          &SearchBuilderSortByMethod{source: source},
		withSortKeys:    &SearchBuilderWithSortKeysMethod{source: source},
		filter:          &SearchBuilderFilterMethod{source: source},
		inOrder:         &SearchBuilderInOrderMethod{source: source},
		paramsMap:       &SearchBuilderParamsMapMethod{source: source},
		timeout:         &SearchBuilderTimeoutMethod{source: source},
		scorer:          &SearchBuilderScorerMethod{source: source},
	}
}

type SearchBuilderClass struct {
	node.Node
	source          *v9src.SearchBuilder
	inKeys          data.Method
	timeout         data.Method
	scorer          data.Method
	filter          data.Method
	paramsMap       data.Method
	payload         data.Method
	sortBy          data.Method
	withSortKeys    data.Method
	param           data.Method
	inOrder         data.Method
	noStopWords     data.Method
	expander        data.Method
	geoFilter       data.Method
	returnAs        data.Method
	run             data.Method
	slop            data.Method
	verbatim        data.Method
	language        data.Method
	returnFields    data.Method
	dialect         data.Method
	limit           data.Method
	countOnly       data.Method
	noContent       data.Method
	explainScore    data.Method
	withPayloads    data.Method
	inFields        data.Method
	withScores      data.Method
	withSortByCount data.Method
}

func (s *SearchBuilderClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewSearchBuilderClassFrom(&v9src.SearchBuilder{}), ctx.CreateBaseContext()), nil
}

func (s *SearchBuilderClass) GetName() string         { return "redis\\SearchBuilder" }
func (s *SearchBuilderClass) GetExtend() *string      { return nil }
func (s *SearchBuilderClass) GetImplements() []string { return nil }
func (s *SearchBuilderClass) AsString() string        { return "SearchBuilder{}" }
func (s *SearchBuilderClass) GetSource() any          { return s.source }
func (s *SearchBuilderClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "withSortByCount":
		return s.withSortByCount, true
	case "noStopWords":
		return s.noStopWords, true
	case "filter":
		return s.filter, true
	case "geoFilter":
		return s.geoFilter, true
	case "inFields":
		return s.inFields, true
	case "noContent":
		return s.noContent, true
	case "returnFields":
		return s.returnFields, true
	case "slop":
		return s.slop, true
	case "verbatim":
		return s.verbatim, true
	case "explainScore":
		return s.explainScore, true
	case "timeout":
		return s.timeout, true
	case "withPayloads":
		return s.withPayloads, true
	case "expander":
		return s.expander, true
	case "inKeys":
		return s.inKeys, true
	case "dialect":
		return s.dialect, true
	case "withScores":
		return s.withScores, true
	case "paramsMap":
		return s.paramsMap, true
	case "run":
		return s.run, true
	case "scorer":
		return s.scorer, true
	case "withSortKeys":
		return s.withSortKeys, true
	case "returnAs":
		return s.returnAs, true
	case "language":
		return s.language, true
	case "sortBy":
		return s.sortBy, true
	case "param":
		return s.param, true
	case "payload":
		return s.payload, true
	case "inOrder":
		return s.inOrder, true
	case "limit":
		return s.limit, true
	case "countOnly":
		return s.countOnly, true
	}
	return nil, false
}

func (s *SearchBuilderClass) GetMethods() []data.Method {
	return []data.Method{
		s.returnAs,
		s.filter,
		s.limit,
		s.slop,
		s.dialect,
		s.inFields,
		s.paramsMap,
		s.scorer,
		s.language,
		s.withScores,
		s.explainScore,
		s.withSortKeys,
		s.geoFilter,
		s.returnFields,
		s.inKeys,
		s.sortBy,
		s.noStopWords,
		s.timeout,
		s.withPayloads,
		s.expander,
		s.param,
		s.payload,
		s.run,
		s.inOrder,
		s.noContent,
		s.verbatim,
		s.countOnly,
		s.withSortByCount,
	}
}

func (s *SearchBuilderClass) GetConstruct() data.Method { return nil }

func (s *SearchBuilderClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *SearchBuilderClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *SearchBuilderClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
