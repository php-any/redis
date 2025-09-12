package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClusterShardsMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClusterShardsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterShards(ctx.GoContext())
	return data.NewClassValue(NewClusterShardsCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClusterShardsMethod) GetName() string            { return "clusterShards" }
func (h *PipelinerClusterShardsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClusterShardsMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClusterShardsMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClusterShardsMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClusterShardsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
