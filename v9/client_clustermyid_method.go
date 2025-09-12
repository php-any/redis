package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClusterMyIDMethod struct {
	source *v9src.Client
}

func (h *ClientClusterMyIDMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterMyID(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClusterMyIDMethod) GetName() string            { return "clusterMyID" }
func (h *ClientClusterMyIDMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClusterMyIDMethod) GetIsStatic() bool          { return true }
func (h *ClientClusterMyIDMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClusterMyIDMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClusterMyIDMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
