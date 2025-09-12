package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntPointerSliceCmdErrMethod struct {
	source *v9src.IntPointerSliceCmd
}

func (h *IntPointerSliceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *IntPointerSliceCmdErrMethod) GetName() string               { return "err" }
func (h *IntPointerSliceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntPointerSliceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *IntPointerSliceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntPointerSliceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntPointerSliceCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
