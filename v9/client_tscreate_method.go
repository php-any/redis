package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientTSCreateMethod struct {
	source *v9src.Client
}

func (h *ClientTSCreateMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.TSCreate(ctx.GoContext(), param1)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientTSCreateMethod) GetName() string            { return "tSCreate" }
func (h *ClientTSCreateMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientTSCreateMethod) GetIsStatic() bool          { return true }
func (h *ClientTSCreateMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientTSCreateMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientTSCreateMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
