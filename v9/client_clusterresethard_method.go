package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClusterResetHardMethod struct {
	source *v9src.Client
}

func (h *ClientClusterResetHardMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterResetHard(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClusterResetHardMethod) GetName() string            { return "clusterResetHard" }
func (h *ClientClusterResetHardMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClusterResetHardMethod) GetIsStatic() bool          { return true }
func (h *ClientClusterResetHardMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClusterResetHardMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClusterResetHardMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
