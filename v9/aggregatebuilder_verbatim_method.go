package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateBuilderVerbatimMethod struct {
	source *v9src.AggregateBuilder
}

func (h *AggregateBuilderVerbatimMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Verbatim()
	return data.NewClassValue(NewAggregateBuilderClassFrom(ret0), ctx), nil
}

func (h *AggregateBuilderVerbatimMethod) GetName() string               { return "verbatim" }
func (h *AggregateBuilderVerbatimMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AggregateBuilderVerbatimMethod) GetIsStatic() bool             { return true }
func (h *AggregateBuilderVerbatimMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AggregateBuilderVerbatimMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AggregateBuilderVerbatimMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
