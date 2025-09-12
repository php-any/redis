package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamFullCmdResultMethod struct {
	source *v9src.XInfoStreamFullCmd
}

func (h *XInfoStreamFullCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *XInfoStreamFullCmdResultMethod) GetName() string               { return "result" }
func (h *XInfoStreamFullCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoStreamFullCmdResultMethod) GetIsStatic() bool             { return true }
func (h *XInfoStreamFullCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoStreamFullCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoStreamFullCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
