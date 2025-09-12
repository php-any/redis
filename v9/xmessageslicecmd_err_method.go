package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XMessageSliceCmdErrMethod struct {
	source *v9src.XMessageSliceCmd
}

func (h *XMessageSliceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *XMessageSliceCmdErrMethod) GetName() string               { return "err" }
func (h *XMessageSliceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XMessageSliceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *XMessageSliceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XMessageSliceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XMessageSliceCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
