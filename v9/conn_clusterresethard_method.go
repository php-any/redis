package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClusterResetHardMethod struct {
	source *v9src.Conn
}

func (h *ConnClusterResetHardMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterResetHard(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClusterResetHardMethod) GetName() string            { return "clusterResetHard" }
func (h *ConnClusterResetHardMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClusterResetHardMethod) GetIsStatic() bool          { return true }
func (h *ConnClusterResetHardMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClusterResetHardMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClusterResetHardMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
