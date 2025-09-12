package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateBuilderAddScoresMethod struct {
	source *v9src.AggregateBuilder
}

func (h *AggregateBuilderAddScoresMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.AddScores()
	return data.NewClassValue(NewAggregateBuilderClassFrom(ret0), ctx), nil
}

func (h *AggregateBuilderAddScoresMethod) GetName() string               { return "addScores" }
func (h *AggregateBuilderAddScoresMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AggregateBuilderAddScoresMethod) GetIsStatic() bool             { return true }
func (h *AggregateBuilderAddScoresMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AggregateBuilderAddScoresMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AggregateBuilderAddScoresMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
