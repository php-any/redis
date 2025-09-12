package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerTSMAddMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerTSMAddMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[[][]interface{}](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.TSMAdd(ctx.GoContext(), param1)
	return data.NewClassValue(NewIntSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerTSMAddMethod) GetName() string            { return "tSMAdd" }
func (h *PipelinerTSMAddMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerTSMAddMethod) GetIsStatic() bool          { return true }
func (h *PipelinerTSMAddMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerTSMAddMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerTSMAddMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
