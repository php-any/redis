package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TopKInfoCmdResultMethod struct {
	source *v9src.TopKInfoCmd
}

func (h *TopKInfoCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *TopKInfoCmdResultMethod) GetName() string               { return "result" }
func (h *TopKInfoCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TopKInfoCmdResultMethod) GetIsStatic() bool             { return true }
func (h *TopKInfoCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TopKInfoCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TopKInfoCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
