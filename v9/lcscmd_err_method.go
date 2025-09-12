package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type LCSCmdErrMethod struct {
	source *v9src.LCSCmd
}

func (h *LCSCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *LCSCmdErrMethod) GetName() string               { return "err" }
func (h *LCSCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *LCSCmdErrMethod) GetIsStatic() bool             { return true }
func (h *LCSCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *LCSCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *LCSCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
