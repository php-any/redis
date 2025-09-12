package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FloatSliceCmdErrMethod struct {
	source *v9src.FloatSliceCmd
}

func (h *FloatSliceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *FloatSliceCmdErrMethod) GetName() string               { return "err" }
func (h *FloatSliceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FloatSliceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *FloatSliceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FloatSliceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FloatSliceCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
