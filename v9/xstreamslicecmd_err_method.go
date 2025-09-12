package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XStreamSliceCmdErrMethod struct {
	source *v9src.XStreamSliceCmd
}

func (h *XStreamSliceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *XStreamSliceCmdErrMethod) GetName() string               { return "err" }
func (h *XStreamSliceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XStreamSliceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *XStreamSliceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XStreamSliceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XStreamSliceCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
