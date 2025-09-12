package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SliceCmdErrMethod struct {
	source *v9src.SliceCmd
}

func (h *SliceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *SliceCmdErrMethod) GetName() string               { return "err" }
func (h *SliceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SliceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *SliceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SliceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SliceCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
