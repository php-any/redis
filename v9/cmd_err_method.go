package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdErrMethod struct {
	source *v9src.Cmd
}

func (h *CmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *CmdErrMethod) GetName() string               { return "err" }
func (h *CmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdErrMethod) GetIsStatic() bool             { return true }
func (h *CmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
