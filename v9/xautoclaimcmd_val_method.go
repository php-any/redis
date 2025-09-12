package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimCmdValMethod struct {
	source *v9src.XAutoClaimCmd
}

func (h *XAutoClaimCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Val()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *XAutoClaimCmdValMethod) GetName() string               { return "val" }
func (h *XAutoClaimCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XAutoClaimCmdValMethod) GetIsStatic() bool             { return true }
func (h *XAutoClaimCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XAutoClaimCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XAutoClaimCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
