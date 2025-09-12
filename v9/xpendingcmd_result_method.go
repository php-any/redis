package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingCmdResultMethod struct {
	source *v9src.XPendingCmd
}

func (h *XPendingCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *XPendingCmdResultMethod) GetName() string               { return "result" }
func (h *XPendingCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XPendingCmdResultMethod) GetIsStatic() bool             { return true }
func (h *XPendingCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XPendingCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XPendingCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
