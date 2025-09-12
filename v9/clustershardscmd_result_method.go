package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterShardsCmdResultMethod struct {
	source *v9src.ClusterShardsCmd
}

func (h *ClusterShardsCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *ClusterShardsCmdResultMethod) GetName() string               { return "result" }
func (h *ClusterShardsCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterShardsCmdResultMethod) GetIsStatic() bool             { return true }
func (h *ClusterShardsCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterShardsCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterShardsCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
