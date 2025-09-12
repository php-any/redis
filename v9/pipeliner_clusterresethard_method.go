package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClusterResetHardMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClusterResetHardMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterResetHard(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClusterResetHardMethod) GetName() string            { return "clusterResetHard" }
func (h *PipelinerClusterResetHardMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClusterResetHardMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClusterResetHardMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClusterResetHardMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClusterResetHardMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
