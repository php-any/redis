package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientJSONTypeMethod struct {
	source *v9src.Client
}

func (h *ClientJSONTypeMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[string](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.JSONType(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewJSONSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ClientJSONTypeMethod) GetName() string            { return "jSONType" }
func (h *ClientJSONTypeMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientJSONTypeMethod) GetIsStatic() bool          { return true }
func (h *ClientJSONTypeMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *ClientJSONTypeMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *ClientJSONTypeMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
