package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClusterSaveConfigMethod struct {
	source *v9src.Client
}

func (h *ClientClusterSaveConfigMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterSaveConfig(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClusterSaveConfigMethod) GetName() string            { return "clusterSaveConfig" }
func (h *ClientClusterSaveConfigMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClusterSaveConfigMethod) GetIsStatic() bool          { return true }
func (h *ClientClusterSaveConfigMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClusterSaveConfigMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClusterSaveConfigMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
