package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SlowLogCmdNameMethod struct {
	source *v9src.SlowLogCmd
}

func (h *SlowLogCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *SlowLogCmdNameMethod) GetName() string               { return "name" }
func (h *SlowLogCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SlowLogCmdNameMethod) GetIsStatic() bool             { return true }
func (h *SlowLogCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SlowLogCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SlowLogCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
