package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FloatSliceCmdNameMethod struct {
	source *v9src.FloatSliceCmd
}

func (h *FloatSliceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *FloatSliceCmdNameMethod) GetName() string               { return "name" }
func (h *FloatSliceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FloatSliceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *FloatSliceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FloatSliceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FloatSliceCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
