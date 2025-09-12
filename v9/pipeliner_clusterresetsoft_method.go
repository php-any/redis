package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClusterResetSoftMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClusterResetSoftMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterResetSoft(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClusterResetSoftMethod) GetName() string            { return "clusterResetSoft" }
func (h *PipelinerClusterResetSoftMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClusterResetSoftMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClusterResetSoftMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClusterResetSoftMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClusterResetSoftMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
