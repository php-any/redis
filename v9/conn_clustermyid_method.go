package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClusterMyIDMethod struct {
	source *v9src.Conn
}

func (h *ConnClusterMyIDMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterMyID(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClusterMyIDMethod) GetName() string            { return "clusterMyID" }
func (h *ConnClusterMyIDMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClusterMyIDMethod) GetIsStatic() bool          { return true }
func (h *ConnClusterMyIDMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClusterMyIDMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClusterMyIDMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
