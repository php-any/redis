package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFunctionDeleteMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFunctionDeleteMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.FunctionDelete(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFunctionDeleteMethod) GetName() string            { return "functionDelete" }
func (h *PipelinerFunctionDeleteMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFunctionDeleteMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFunctionDeleteMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerFunctionDeleteMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerFunctionDeleteMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
