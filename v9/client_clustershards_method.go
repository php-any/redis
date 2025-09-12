package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClusterShardsMethod struct {
	source *v9src.Client
}

func (h *ClientClusterShardsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterShards(ctx.GoContext())
	return data.NewClassValue(NewClusterShardsCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClusterShardsMethod) GetName() string            { return "clusterShards" }
func (h *ClientClusterShardsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClusterShardsMethod) GetIsStatic() bool          { return true }
func (h *ClientClusterShardsMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClusterShardsMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClusterShardsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
