package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerTDigestMaxMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerTDigestMaxMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.TDigestMax(ctx.GoContext(), param1)
	return data.NewClassValue(NewFloatCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerTDigestMaxMethod) GetName() string            { return "tDigestMax" }
func (h *PipelinerTDigestMaxMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerTDigestMaxMethod) GetIsStatic() bool          { return true }
func (h *PipelinerTDigestMaxMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerTDigestMaxMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerTDigestMaxMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
