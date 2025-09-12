package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterSlotsCmdResultMethod struct {
	source *v9src.ClusterSlotsCmd
}

func (h *ClusterSlotsCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *ClusterSlotsCmdResultMethod) GetName() string               { return "result" }
func (h *ClusterSlotsCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterSlotsCmdResultMethod) GetIsStatic() bool             { return true }
func (h *ClusterSlotsCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterSlotsCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterSlotsCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
