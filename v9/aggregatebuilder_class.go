package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewAggregateBuilderClass() data.ClassStmt {
	return &AggregateBuilderClass{
		source:     nil,
		timeout:    &AggregateBuilderTimeoutMethod{source: nil},
		run:        &AggregateBuilderRunMethod{source: nil},
		addScores:  &AggregateBuilderAddScoresMethod{source: nil},
		reduceAs:   &AggregateBuilderReduceAsMethod{source: nil},
		filter:     &AggregateBuilderFilterMethod{source: nil},
		withCursor: &AggregateBuilderWithCursorMethod{source: nil},
		dialect:    &AggregateBuilderDialectMethod{source: nil},
		scorer:     &AggregateBuilderScorerMethod{source: nil},
		verbatim:   &AggregateBuilderVerbatimMethod{source: nil},
		groupBy:    &AggregateBuilderGroupByMethod{source: nil},
		load:       &AggregateBuilderLoadMethod{source: nil},
		apply:      &AggregateBuilderApplyMethod{source: nil},
		loadAll:    &AggregateBuilderLoadAllMethod{source: nil},
		params:     &AggregateBuilderParamsMethod{source: nil},
		reduce:     &AggregateBuilderReduceMethod{source: nil},
		sortByMax:  &AggregateBuilderSortByMaxMethod{source: nil},
		sortBy:     &AggregateBuilderSortByMethod{source: nil},
	}
}

func NewAggregateBuilderClassFrom(source *v9src.AggregateBuilder) data.ClassStmt {
	return &AggregateBuilderClass{
		source:     source,
		verbatim:   &AggregateBuilderVerbatimMethod{source: source},
		groupBy:    &AggregateBuilderGroupByMethod{source: source},
		withCursor: &AggregateBuilderWithCursorMethod{source: source},
		timeout:    &AggregateBuilderTimeoutMethod{source: source},
		loadAll:    &AggregateBuilderLoadAllMethod{source: source},
		sortBy:     &AggregateBuilderSortByMethod{source: source},
		reduceAs:   &AggregateBuilderReduceAsMethod{source: source},
		filter:     &AggregateBuilderFilterMethod{source: source},
		apply:      &AggregateBuilderApplyMethod{source: source},
		dialect:    &AggregateBuilderDialectMethod{source: source},
		run:        &AggregateBuilderRunMethod{source: source},
		sortByMax:  &AggregateBuilderSortByMaxMethod{source: source},
		reduce:     &AggregateBuilderReduceMethod{source: source},
		addScores:  &AggregateBuilderAddScoresMethod{source: source},
		load:       &AggregateBuilderLoadMethod{source: source},
		params:     &AggregateBuilderParamsMethod{source: source},
		scorer:     &AggregateBuilderScorerMethod{source: source},
	}
}

type AggregateBuilderClass struct {
	node.Node
	source     *v9src.AggregateBuilder
	reduce     data.Method
	sortByMax  data.Method
	sortBy     data.Method
	run        data.Method
	verbatim   data.Method
	reduceAs   data.Method
	loadAll    data.Method
	filter     data.Method
	dialect    data.Method
	load       data.Method
	timeout    data.Method
	addScores  data.Method
	apply      data.Method
	params     data.Method
	scorer     data.Method
	withCursor data.Method
	groupBy    data.Method
}

func (s *AggregateBuilderClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewAggregateBuilderClassFrom(&v9src.AggregateBuilder{}), ctx.CreateBaseContext()), nil
}

func (s *AggregateBuilderClass) GetName() string         { return "redis\\AggregateBuilder" }
func (s *AggregateBuilderClass) GetExtend() *string      { return nil }
func (s *AggregateBuilderClass) GetImplements() []string { return nil }
func (s *AggregateBuilderClass) AsString() string        { return "AggregateBuilder{}" }
func (s *AggregateBuilderClass) GetSource() any          { return s.source }
func (s *AggregateBuilderClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "addScores":
		return s.addScores, true
	case "load":
		return s.load, true
	case "params":
		return s.params, true
	case "dialect":
		return s.dialect, true
	case "apply":
		return s.apply, true
	case "sortByMax":
		return s.sortByMax, true
	case "reduce":
		return s.reduce, true
	case "filter":
		return s.filter, true
	case "loadAll":
		return s.loadAll, true
	case "scorer":
		return s.scorer, true
	case "reduceAs":
		return s.reduceAs, true
	case "run":
		return s.run, true
	case "verbatim":
		return s.verbatim, true
	case "groupBy":
		return s.groupBy, true
	case "sortBy":
		return s.sortBy, true
	case "timeout":
		return s.timeout, true
	case "withCursor":
		return s.withCursor, true
	}
	return nil, false
}

func (s *AggregateBuilderClass) GetMethods() []data.Method {
	return []data.Method{
		s.sortByMax,
		s.addScores,
		s.apply,
		s.timeout,
		s.verbatim,
		s.withCursor,
		s.loadAll,
		s.reduceAs,
		s.dialect,
		s.load,
		s.run,
		s.params,
		s.groupBy,
		s.scorer,
		s.filter,
		s.reduce,
		s.sortBy,
	}
}

func (s *AggregateBuilderClass) GetConstruct() data.Method { return nil }

func (s *AggregateBuilderClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *AggregateBuilderClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *AggregateBuilderClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
