package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClusterSaveConfigMethod struct {
	source *v9src.Conn
}

func (h *ConnClusterSaveConfigMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterSaveConfig(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClusterSaveConfigMethod) GetName() string            { return "clusterSaveConfig" }
func (h *ConnClusterSaveConfigMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClusterSaveConfigMethod) GetIsStatic() bool          { return true }
func (h *ConnClusterSaveConfigMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClusterSaveConfigMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClusterSaveConfigMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
