package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClusterInfoMethod struct {
	source *v9src.Conn
}

func (h *ConnClusterInfoMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterInfo(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClusterInfoMethod) GetName() string            { return "clusterInfo" }
func (h *ConnClusterInfoMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClusterInfoMethod) GetIsStatic() bool          { return true }
func (h *ConnClusterInfoMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClusterInfoMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClusterInfoMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
