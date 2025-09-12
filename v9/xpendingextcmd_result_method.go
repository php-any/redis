package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingExtCmdResultMethod struct {
	source *v9src.XPendingExtCmd
}

func (h *XPendingExtCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *XPendingExtCmdResultMethod) GetName() string               { return "result" }
func (h *XPendingExtCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XPendingExtCmdResultMethod) GetIsStatic() bool             { return true }
func (h *XPendingExtCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XPendingExtCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XPendingExtCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
