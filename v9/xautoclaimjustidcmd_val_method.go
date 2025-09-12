package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimJustIDCmdValMethod struct {
	source *v9src.XAutoClaimJustIDCmd
}

func (h *XAutoClaimJustIDCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Val()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *XAutoClaimJustIDCmdValMethod) GetName() string               { return "val" }
func (h *XAutoClaimJustIDCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XAutoClaimJustIDCmdValMethod) GetIsStatic() bool             { return true }
func (h *XAutoClaimJustIDCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XAutoClaimJustIDCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XAutoClaimJustIDCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
