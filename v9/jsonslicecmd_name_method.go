package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type JSONSliceCmdNameMethod struct {
	source *v9src.JSONSliceCmd
}

func (h *JSONSliceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *JSONSliceCmdNameMethod) GetName() string               { return "name" }
func (h *JSONSliceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *JSONSliceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *JSONSliceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *JSONSliceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *JSONSliceCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
