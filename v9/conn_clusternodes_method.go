package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClusterNodesMethod struct {
	source *v9src.Conn
}

func (h *ConnClusterNodesMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterNodes(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClusterNodesMethod) GetName() string            { return "clusterNodes" }
func (h *ConnClusterNodesMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClusterNodesMethod) GetIsStatic() bool          { return true }
func (h *ConnClusterNodesMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClusterNodesMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClusterNodesMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
