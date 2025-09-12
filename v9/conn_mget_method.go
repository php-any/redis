package v9

import (
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnMGetMethod struct {
	source *v9src.Conn
}

func (h *ConnMGetMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	param1 := make([]string, 0)
	v, _ := ctx.GetIndexValue(0)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			if vv, err := utils.Convert[string](avv); err == nil {
				param1 = append(param1, vv)
			}
		}
	}

	ret0 := h.source.MGet(ctx.GoContext(), param1...)
	return data.NewClassValue(NewSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnMGetMethod) GetName() string            { return "mGet" }
func (h *ConnMGetMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnMGetMethod) GetIsStatic() bool          { return true }
func (h *ConnMGetMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnMGetMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnMGetMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
