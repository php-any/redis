package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClusterInfoMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClusterInfoMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterInfo(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClusterInfoMethod) GetName() string            { return "clusterInfo" }
func (h *PipelinerClusterInfoMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClusterInfoMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClusterInfoMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClusterInfoMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClusterInfoMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
