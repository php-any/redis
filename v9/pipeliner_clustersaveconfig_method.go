package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClusterSaveConfigMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClusterSaveConfigMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterSaveConfig(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClusterSaveConfigMethod) GetName() string            { return "clusterSaveConfig" }
func (h *PipelinerClusterSaveConfigMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClusterSaveConfigMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClusterSaveConfigMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClusterSaveConfigMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClusterSaveConfigMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
