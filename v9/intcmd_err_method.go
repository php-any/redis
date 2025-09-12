package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntCmdErrMethod struct {
	source *v9src.IntCmd
}

func (h *IntCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *IntCmdErrMethod) GetName() string               { return "err" }
func (h *IntCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntCmdErrMethod) GetIsStatic() bool             { return true }
func (h *IntCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
