package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CreateIndexBuilderNoOffsetsMethod struct {
	source *v9src.CreateIndexBuilder
}

func (h *CreateIndexBuilderNoOffsetsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.NoOffsets()
	return data.NewClassValue(NewCreateIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *CreateIndexBuilderNoOffsetsMethod) GetName() string               { return "noOffsets" }
func (h *CreateIndexBuilderNoOffsetsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CreateIndexBuilderNoOffsetsMethod) GetIsStatic() bool             { return true }
func (h *CreateIndexBuilderNoOffsetsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CreateIndexBuilderNoOffsetsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CreateIndexBuilderNoOffsetsMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
