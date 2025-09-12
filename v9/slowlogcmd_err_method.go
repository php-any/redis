package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SlowLogCmdErrMethod struct {
	source *v9src.SlowLogCmd
}

func (h *SlowLogCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *SlowLogCmdErrMethod) GetName() string               { return "err" }
func (h *SlowLogCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SlowLogCmdErrMethod) GetIsStatic() bool             { return true }
func (h *SlowLogCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SlowLogCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SlowLogCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
