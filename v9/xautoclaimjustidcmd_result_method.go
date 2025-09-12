package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimJustIDCmdResultMethod struct {
	source *v9src.XAutoClaimJustIDCmd
}

func (h *XAutoClaimJustIDCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1, ret2 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1), data.NewAnyValue(ret2)}), nil
}

func (h *XAutoClaimJustIDCmdResultMethod) GetName() string               { return "result" }
func (h *XAutoClaimJustIDCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XAutoClaimJustIDCmdResultMethod) GetIsStatic() bool             { return true }
func (h *XAutoClaimJustIDCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XAutoClaimJustIDCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XAutoClaimJustIDCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
