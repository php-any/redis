package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CFInfoCmdErrMethod struct {
	source *v9src.CFInfoCmd
}

func (h *CFInfoCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *CFInfoCmdErrMethod) GetName() string               { return "err" }
func (h *CFInfoCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CFInfoCmdErrMethod) GetIsStatic() bool             { return true }
func (h *CFInfoCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CFInfoCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CFInfoCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
