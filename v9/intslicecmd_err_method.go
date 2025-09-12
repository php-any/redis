package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntSliceCmdErrMethod struct {
	source *v9src.IntSliceCmd
}

func (h *IntSliceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *IntSliceCmdErrMethod) GetName() string               { return "err" }
func (h *IntSliceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntSliceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *IntSliceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntSliceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntSliceCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
