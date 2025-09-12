package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderVerbatimMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderVerbatimMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Verbatim()
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderVerbatimMethod) GetName() string               { return "verbatim" }
func (h *SearchBuilderVerbatimMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SearchBuilderVerbatimMethod) GetIsStatic() bool             { return true }
func (h *SearchBuilderVerbatimMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SearchBuilderVerbatimMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SearchBuilderVerbatimMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
