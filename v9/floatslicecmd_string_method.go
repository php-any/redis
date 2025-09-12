package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FloatSliceCmdStringMethod struct {
	source *v9src.FloatSliceCmd
}

func (h *FloatSliceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *FloatSliceCmdStringMethod) GetName() string               { return "string" }
func (h *FloatSliceCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FloatSliceCmdStringMethod) GetIsStatic() bool             { return true }
func (h *FloatSliceCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FloatSliceCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FloatSliceCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
