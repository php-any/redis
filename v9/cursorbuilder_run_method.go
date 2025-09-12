package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CursorBuilderRunMethod struct {
	source *v9src.CursorBuilder
}

func (h *CursorBuilderRunMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Run()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CursorBuilderRunMethod) GetName() string               { return "run" }
func (h *CursorBuilderRunMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CursorBuilderRunMethod) GetIsStatic() bool             { return true }
func (h *CursorBuilderRunMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CursorBuilderRunMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CursorBuilderRunMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
