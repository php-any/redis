package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringSliceCmdErrMethod struct {
	source *v9src.StringSliceCmd
}

func (h *StringSliceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *StringSliceCmdErrMethod) GetName() string               { return "err" }
func (h *StringSliceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringSliceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *StringSliceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringSliceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringSliceCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
