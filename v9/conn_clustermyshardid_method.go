package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClusterMyShardIDMethod struct {
	source *v9src.Conn
}

func (h *ConnClusterMyShardIDMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterMyShardID(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClusterMyShardIDMethod) GetName() string            { return "clusterMyShardID" }
func (h *ConnClusterMyShardIDMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClusterMyShardIDMethod) GetIsStatic() bool          { return true }
func (h *ConnClusterMyShardIDMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClusterMyShardIDMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClusterMyShardIDMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
