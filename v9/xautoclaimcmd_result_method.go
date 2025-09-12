package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimCmdResultMethod struct {
	source *v9src.XAutoClaimCmd
}

func (h *XAutoClaimCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1, ret2 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1), data.NewAnyValue(ret2)}), nil
}

func (h *XAutoClaimCmdResultMethod) GetName() string               { return "result" }
func (h *XAutoClaimCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XAutoClaimCmdResultMethod) GetIsStatic() bool             { return true }
func (h *XAutoClaimCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XAutoClaimCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XAutoClaimCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
