package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FloatSliceCmdArgsMethod struct {
	source *v9src.FloatSliceCmd
}

func (h *FloatSliceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *FloatSliceCmdArgsMethod) GetName() string               { return "args" }
func (h *FloatSliceCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FloatSliceCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *FloatSliceCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FloatSliceCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FloatSliceCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
