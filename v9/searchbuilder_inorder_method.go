package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderInOrderMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderInOrderMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.InOrder()
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderInOrderMethod) GetName() string               { return "inOrder" }
func (h *SearchBuilderInOrderMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SearchBuilderInOrderMethod) GetIsStatic() bool             { return true }
func (h *SearchBuilderInOrderMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SearchBuilderInOrderMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SearchBuilderInOrderMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
