package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClusterMyShardIDMethod struct {
	source *v9src.Client
}

func (h *ClientClusterMyShardIDMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterMyShardID(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClusterMyShardIDMethod) GetName() string            { return "clusterMyShardID" }
func (h *ClientClusterMyShardIDMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClusterMyShardIDMethod) GetIsStatic() bool          { return true }
func (h *ClientClusterMyShardIDMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClusterMyShardIDMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClusterMyShardIDMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
