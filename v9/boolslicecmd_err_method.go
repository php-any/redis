package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BoolSliceCmdErrMethod struct {
	source *v9src.BoolSliceCmd
}

func (h *BoolSliceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *BoolSliceCmdErrMethod) GetName() string               { return "err" }
func (h *BoolSliceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BoolSliceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *BoolSliceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BoolSliceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BoolSliceCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
