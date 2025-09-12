package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClusterFailoverMethod struct {
	source *v9src.Client
}

func (h *ClientClusterFailoverMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterFailover(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClusterFailoverMethod) GetName() string            { return "clusterFailover" }
func (h *ClientClusterFailoverMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClusterFailoverMethod) GetIsStatic() bool          { return true }
func (h *ClientClusterFailoverMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClusterFailoverMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClusterFailoverMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
