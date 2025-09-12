package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type DropIndexBuilderDeleteDocsMethod struct {
	source *v9src.DropIndexBuilder
}

func (h *DropIndexBuilderDeleteDocsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.DeleteDocs()
	return data.NewClassValue(NewDropIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *DropIndexBuilderDeleteDocsMethod) GetName() string               { return "deleteDocs" }
func (h *DropIndexBuilderDeleteDocsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *DropIndexBuilderDeleteDocsMethod) GetIsStatic() bool             { return true }
func (h *DropIndexBuilderDeleteDocsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *DropIndexBuilderDeleteDocsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *DropIndexBuilderDeleteDocsMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
