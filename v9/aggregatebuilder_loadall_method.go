package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateBuilderLoadAllMethod struct {
	source *v9src.AggregateBuilder
}

func (h *AggregateBuilderLoadAllMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.LoadAll()
	return data.NewClassValue(NewAggregateBuilderClassFrom(ret0), ctx), nil
}

func (h *AggregateBuilderLoadAllMethod) GetName() string               { return "loadAll" }
func (h *AggregateBuilderLoadAllMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AggregateBuilderLoadAllMethod) GetIsStatic() bool             { return true }
func (h *AggregateBuilderLoadAllMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AggregateBuilderLoadAllMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AggregateBuilderLoadAllMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
