package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FloatSliceCmdFullNameMethod struct {
	source *v9src.FloatSliceCmd
}

func (h *FloatSliceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *FloatSliceCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *FloatSliceCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FloatSliceCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *FloatSliceCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FloatSliceCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FloatSliceCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
