package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CursorBuilderDelMethod struct {
	source *v9src.CursorBuilder
}

func (h *CursorBuilderDelMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Del()
	return data.NewClassValue(NewCursorBuilderClassFrom(ret0), ctx), nil
}

func (h *CursorBuilderDelMethod) GetName() string               { return "del" }
func (h *CursorBuilderDelMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CursorBuilderDelMethod) GetIsStatic() bool             { return true }
func (h *CursorBuilderDelMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CursorBuilderDelMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CursorBuilderDelMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
