package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFunctionRestoreMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFunctionRestoreMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.FunctionRestore(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFunctionRestoreMethod) GetName() string            { return "functionRestore" }
func (h *PipelinerFunctionRestoreMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFunctionRestoreMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFunctionRestoreMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerFunctionRestoreMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerFunctionRestoreMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
