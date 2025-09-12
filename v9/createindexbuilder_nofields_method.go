package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CreateIndexBuilderNoFieldsMethod struct {
	source *v9src.CreateIndexBuilder
}

func (h *CreateIndexBuilderNoFieldsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.NoFields()
	return data.NewClassValue(NewCreateIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *CreateIndexBuilderNoFieldsMethod) GetName() string               { return "noFields" }
func (h *CreateIndexBuilderNoFieldsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CreateIndexBuilderNoFieldsMethod) GetIsStatic() bool             { return true }
func (h *CreateIndexBuilderNoFieldsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CreateIndexBuilderNoFieldsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CreateIndexBuilderNoFieldsMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
