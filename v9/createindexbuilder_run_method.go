package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CreateIndexBuilderRunMethod struct {
	source *v9src.CreateIndexBuilder
}

func (h *CreateIndexBuilderRunMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Run()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CreateIndexBuilderRunMethod) GetName() string               { return "run" }
func (h *CreateIndexBuilderRunMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CreateIndexBuilderRunMethod) GetIsStatic() bool             { return true }
func (h *CreateIndexBuilderRunMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CreateIndexBuilderRunMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CreateIndexBuilderRunMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
