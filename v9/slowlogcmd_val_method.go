package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SlowLogCmdValMethod struct {
	source *v9src.SlowLogCmd
}

func (h *SlowLogCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *SlowLogCmdValMethod) GetName() string               { return "val" }
func (h *SlowLogCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SlowLogCmdValMethod) GetIsStatic() bool             { return true }
func (h *SlowLogCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SlowLogCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SlowLogCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
