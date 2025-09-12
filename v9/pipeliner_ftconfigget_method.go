package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFTConfigGetMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFTConfigGetMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.FTConfigGet(ctx.GoContext(), param1)
	return data.NewClassValue(NewMapMapStringInterfaceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFTConfigGetMethod) GetName() string            { return "fTConfigGet" }
func (h *PipelinerFTConfigGetMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFTConfigGetMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFTConfigGetMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerFTConfigGetMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerFTConfigGetMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
