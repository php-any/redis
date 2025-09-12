package v9

import (
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClusterDelSlotsMethod struct {
	source *v9src.Conn
}

func (h *ConnClusterDelSlotsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	param1 := make([]int, 0)
	v, _ := ctx.GetIndexValue(0)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			if vv, err := utils.Convert[int](avv); err == nil {
				param1 = append(param1, vv)
			}
		}
	}

	ret0 := h.source.ClusterDelSlots(ctx.GoContext(), param1...)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClusterDelSlotsMethod) GetName() string            { return "clusterDelSlots" }
func (h *ConnClusterDelSlotsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClusterDelSlotsMethod) GetIsStatic() bool          { return true }
func (h *ConnClusterDelSlotsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnClusterDelSlotsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnClusterDelSlotsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
