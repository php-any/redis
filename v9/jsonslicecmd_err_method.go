package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type JSONSliceCmdErrMethod struct {
	source *v9src.JSONSliceCmd
}

func (h *JSONSliceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *JSONSliceCmdErrMethod) GetName() string               { return "err" }
func (h *JSONSliceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *JSONSliceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *JSONSliceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *JSONSliceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *JSONSliceCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
