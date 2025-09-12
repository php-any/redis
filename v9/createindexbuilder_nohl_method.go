package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CreateIndexBuilderNoHLMethod struct {
	source *v9src.CreateIndexBuilder
}

func (h *CreateIndexBuilderNoHLMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.NoHL()
	return data.NewClassValue(NewCreateIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *CreateIndexBuilderNoHLMethod) GetName() string               { return "noHL" }
func (h *CreateIndexBuilderNoHLMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CreateIndexBuilderNoHLMethod) GetIsStatic() bool             { return true }
func (h *CreateIndexBuilderNoHLMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CreateIndexBuilderNoHLMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CreateIndexBuilderNoHLMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
