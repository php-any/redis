package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CursorBuilderReadMethod struct {
	source *v9src.CursorBuilder
}

func (h *CursorBuilderReadMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Read()
	return data.NewClassValue(NewCursorBuilderClassFrom(ret0), ctx), nil
}

func (h *CursorBuilderReadMethod) GetName() string               { return "read" }
func (h *CursorBuilderReadMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CursorBuilderReadMethod) GetIsStatic() bool             { return true }
func (h *CursorBuilderReadMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CursorBuilderReadMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CursorBuilderReadMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
