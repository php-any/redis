package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClusterMyIDMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClusterMyIDMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterMyID(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClusterMyIDMethod) GetName() string            { return "clusterMyID" }
func (h *PipelinerClusterMyIDMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClusterMyIDMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClusterMyIDMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClusterMyIDMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClusterMyIDMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
