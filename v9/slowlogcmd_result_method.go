package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SlowLogCmdResultMethod struct {
	source *v9src.SlowLogCmd
}

func (h *SlowLogCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *SlowLogCmdResultMethod) GetName() string               { return "result" }
func (h *SlowLogCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SlowLogCmdResultMethod) GetIsStatic() bool             { return true }
func (h *SlowLogCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SlowLogCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SlowLogCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
