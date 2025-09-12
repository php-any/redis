package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZSliceCmdErrMethod struct {
	source *v9src.ZSliceCmd
}

func (h *ZSliceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *ZSliceCmdErrMethod) GetName() string               { return "err" }
func (h *ZSliceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZSliceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *ZSliceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZSliceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZSliceCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
