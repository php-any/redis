package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClusterResetSoftMethod struct {
	source *v9src.Conn
}

func (h *ConnClusterResetSoftMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterResetSoft(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClusterResetSoftMethod) GetName() string            { return "clusterResetSoft" }
func (h *ConnClusterResetSoftMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClusterResetSoftMethod) GetIsStatic() bool          { return true }
func (h *ConnClusterResetSoftMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClusterResetSoftMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClusterResetSoftMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
