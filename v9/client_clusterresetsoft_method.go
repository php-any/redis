package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClusterResetSoftMethod struct {
	source *v9src.Client
}

func (h *ClientClusterResetSoftMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterResetSoft(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClusterResetSoftMethod) GetName() string            { return "clusterResetSoft" }
func (h *ClientClusterResetSoftMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClusterResetSoftMethod) GetIsStatic() bool          { return true }
func (h *ClientClusterResetSoftMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClusterResetSoftMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClusterResetSoftMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
