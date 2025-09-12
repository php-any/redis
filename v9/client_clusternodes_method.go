package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClusterNodesMethod struct {
	source *v9src.Client
}

func (h *ClientClusterNodesMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterNodes(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClusterNodesMethod) GetName() string            { return "clusterNodes" }
func (h *ClientClusterNodesMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClusterNodesMethod) GetIsStatic() bool          { return true }
func (h *ClientClusterNodesMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClusterNodesMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClusterNodesMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
