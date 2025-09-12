package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type JSONSliceCmdValMethod struct {
	source *v9src.JSONSliceCmd
}

func (h *JSONSliceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *JSONSliceCmdValMethod) GetName() string               { return "val" }
func (h *JSONSliceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *JSONSliceCmdValMethod) GetIsStatic() bool             { return true }
func (h *JSONSliceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *JSONSliceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *JSONSliceCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
