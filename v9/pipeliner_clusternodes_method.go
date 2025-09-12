package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClusterNodesMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClusterNodesMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterNodes(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClusterNodesMethod) GetName() string            { return "clusterNodes" }
func (h *PipelinerClusterNodesMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClusterNodesMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClusterNodesMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClusterNodesMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClusterNodesMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
