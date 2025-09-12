package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderWithPayloadsMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderWithPayloadsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.WithPayloads()
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderWithPayloadsMethod) GetName() string               { return "withPayloads" }
func (h *SearchBuilderWithPayloadsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SearchBuilderWithPayloadsMethod) GetIsStatic() bool             { return true }
func (h *SearchBuilderWithPayloadsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SearchBuilderWithPayloadsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SearchBuilderWithPayloadsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
