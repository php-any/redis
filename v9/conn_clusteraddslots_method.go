package v9

import (
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClusterAddSlotsMethod struct {
	source *v9src.Conn
}

func (h *ConnClusterAddSlotsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	param1 := make([]int, 0)
	v, _ := ctx.GetIndexValue(0)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			if vv, err := utils.Convert[int](avv); err == nil {
				param1 = append(param1, vv)
			}
		}
	}

	ret0 := h.source.ClusterAddSlots(ctx.GoContext(), param1...)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClusterAddSlotsMethod) GetName() string            { return "clusterAddSlots" }
func (h *ConnClusterAddSlotsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClusterAddSlotsMethod) GetIsStatic() bool          { return true }
func (h *ConnClusterAddSlotsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnClusterAddSlotsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnClusterAddSlotsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
