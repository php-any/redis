package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClusterMyShardIDMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClusterMyShardIDMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterMyShardID(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClusterMyShardIDMethod) GetName() string            { return "clusterMyShardID" }
func (h *PipelinerClusterMyShardIDMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClusterMyShardIDMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClusterMyShardIDMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClusterMyShardIDMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClusterMyShardIDMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
