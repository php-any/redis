package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClusterFailoverMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClusterFailoverMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterFailover(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClusterFailoverMethod) GetName() string            { return "clusterFailover" }
func (h *PipelinerClusterFailoverMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClusterFailoverMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClusterFailoverMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClusterFailoverMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClusterFailoverMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
