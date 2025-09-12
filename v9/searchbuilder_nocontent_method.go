package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderNoContentMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderNoContentMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.NoContent()
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderNoContentMethod) GetName() string               { return "noContent" }
func (h *SearchBuilderNoContentMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SearchBuilderNoContentMethod) GetIsStatic() bool             { return true }
func (h *SearchBuilderNoContentMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SearchBuilderNoContentMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SearchBuilderNoContentMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
