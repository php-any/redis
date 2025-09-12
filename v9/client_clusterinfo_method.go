package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClusterInfoMethod struct {
	source *v9src.Client
}

func (h *ClientClusterInfoMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterInfo(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClusterInfoMethod) GetName() string            { return "clusterInfo" }
func (h *ClientClusterInfoMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClusterInfoMethod) GetIsStatic() bool          { return true }
func (h *ClientClusterInfoMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClusterInfoMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClusterInfoMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
