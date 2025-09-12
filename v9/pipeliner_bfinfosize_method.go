package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerBFInfoSizeMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerBFInfoSizeMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.BFInfoSize(ctx.GoContext(), param1)
	return data.NewClassValue(NewBFInfoCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerBFInfoSizeMethod) GetName() string            { return "bFInfoSize" }
func (h *PipelinerBFInfoSizeMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerBFInfoSizeMethod) GetIsStatic() bool          { return true }
func (h *PipelinerBFInfoSizeMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerBFInfoSizeMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerBFInfoSizeMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
