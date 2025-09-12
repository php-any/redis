package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FloatSliceCmdValMethod struct {
	source *v9src.FloatSliceCmd
}

func (h *FloatSliceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *FloatSliceCmdValMethod) GetName() string               { return "val" }
func (h *FloatSliceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FloatSliceCmdValMethod) GetIsStatic() bool             { return true }
func (h *FloatSliceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FloatSliceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FloatSliceCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
