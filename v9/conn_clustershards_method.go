package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClusterShardsMethod struct {
	source *v9src.Conn
}

func (h *ConnClusterShardsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterShards(ctx.GoContext())
	return data.NewClassValue(NewClusterShardsCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClusterShardsMethod) GetName() string            { return "clusterShards" }
func (h *ConnClusterShardsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClusterShardsMethod) GetIsStatic() bool          { return true }
func (h *ConnClusterShardsMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClusterShardsMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClusterShardsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
