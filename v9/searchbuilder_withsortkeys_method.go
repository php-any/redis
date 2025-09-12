package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderWithSortKeysMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderWithSortKeysMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.WithSortKeys()
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderWithSortKeysMethod) GetName() string               { return "withSortKeys" }
func (h *SearchBuilderWithSortKeysMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SearchBuilderWithSortKeysMethod) GetIsStatic() bool             { return true }
func (h *SearchBuilderWithSortKeysMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SearchBuilderWithSortKeysMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SearchBuilderWithSortKeysMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
